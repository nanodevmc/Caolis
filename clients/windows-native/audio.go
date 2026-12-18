package main

import (
	"bufio"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/flac"
	"github.com/gopxl/beep/v2/mp3"
	"github.com/gopxl/beep/v2/vorbis"
	"github.com/gopxl/beep/v2/wav"
	"github.com/nanodevmc/caolis/internal/loudness"
	"github.com/nanodevmc/caolis/internal/online"
)

const sampleRate = 44100
const bytesPerFrame = 4

// pcmSource owns the decoder and converts it to the format used by WASAPI.
// The output position is measured in frames so seeks never split a sample.
type pcmSource struct {
	mu             sync.Mutex
	decoder        beep.StreamSeekCloser
	format         beep.Format
	stream         beep.Streamer
	frames, length int64
	carry          []byte
	scratch        [][2]float64
	pcmBuffer      []byte
	ended          bool
	decodeErr      error
	volume         atomic.Uint64
	normalize      atomic.Bool
	loudness       *loudness.Normalizer
	samples        []float32
	samplesTaken   bool
	sampleData     atomic.Pointer[[]float32]
	telemetry      atomic.Pointer[pcmTelemetry]
	network        *cachedStream
}

// Streaming MP3 decoders do not scan the entire file for a length or seek table.
// The catalogue duration is used until the completed cache can be reopened.
func openStreamingPCM(stream *cachedStream, seconds int) (*pcmSource, error) {
	d, format, err := mp3.Decode(readCloser{bufio.NewReaderSize(stream, 32<<10), stream})
	if err != nil {
		_ = stream.Close()
		return nil, err
	}
	if format.SampleRate <= 0 {
		_ = d.Close()
		return nil, errors.New("invalid sample rate")
	}
	p := &pcmSource{decoder: d, format: format, network: stream}
	p.setVolume(1)
	p.resetStream()
	// The catalogue duration can be inaccurate. Hold a short tail so the
	// actual end of a stream fades out even when its length is unknown.
	p.stream = newTailFader(p.stream, sampleRate/2)
	p.length = int64(max(0, seconds)) * sampleRate
	p.publish()
	return p, nil
}

func (p *pcmSource) abort() {
	if p != nil && p.network != nil {
		p.network.abort()
	}
}

// Advance a newly opened stream without sending samples to an output device.
// Playback can resume as soon as the requested portion has arrived, while the
// remainder continues downloading into the cache.
func (p *pcmSource) advanceStream(ctx context.Context, seconds float64) error {
	if math.IsNaN(seconds) || math.IsInf(seconds, 0) || seconds < 0 || seconds >= float64(1<<63-1)/(sampleRate*bytesPerFrame) {
		return errors.New("invalid stream position")
	}
	remaining := int64(seconds*sampleRate) * bytesPerFrame
	var buf [8192]byte
	for remaining > 0 {
		if err := ctx.Err(); err != nil {
			return err
		}
		n, err := p.Read(buf[:min(int64(len(buf)), remaining)])
		remaining -= int64(n)
		if err != nil {
			return err
		}
		if n == 0 {
			return io.ErrNoProgress
		}
	}
	return nil
}

type pcmTelemetry struct {
	position, duration float64
	ended              bool
}

func openPCM(path string) (*pcmSource, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	var d beep.StreamSeekCloser
	var format beep.Format
	switch strings.ToLower(filepath.Ext(path)) {
	case ".mp3":
		d, format, err = mp3.Decode(f)
	case ".wav", ".wave":
		d, format, err = wav.Decode(f)
	case ".flac":
		d, format, err = flac.Decode(f)
	case ".ogg", ".oga":
		d, format, err = vorbis.Decode(f)
	case ".aif", ".aiff":
		d, format, err = decodeAIFF(f)
		if err != nil {
			_ = f.Close()
			return openMediaFoundationPCM(path)
		}
	case ".aac", ".m4a", ".opus", ".wma":
		_ = f.Close()
		return openMediaFoundationPCM(path)
	default:
		err = fmt.Errorf("unsupported audio format %q", filepath.Ext(path))
	}
	if err != nil {
		f.Close()
		// Ogg containers may contain Opus rather than Vorbis.
		if ext := strings.ToLower(filepath.Ext(path)); ext == ".ogg" || ext == ".oga" {
			return openMediaFoundationPCM(path)
		}
		return nil, err
	}
	if format.SampleRate <= 0 {
		d.Close()
		return nil, errors.New("invalid sample rate")
	}
	p := &pcmSource{decoder: d, format: format}
	p.setVolume(1)
	p.resetStream()
	p.publish()
	return p, nil
}

func (p *pcmSource) resetStream() {
	p.stream = p.decoder
	if p.format.SampleRate != sampleRate {
		p.stream = beep.Resample(4, p.format.SampleRate, sampleRate, p.decoder)
	}
	p.length = int64(float64(p.decoder.Len()) * sampleRate / float64(p.format.SampleRate))
	p.carry = nil
	p.ended = false
	p.decodeErr = nil
}

func (p *pcmSource) Read(dst []byte) (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(dst) == 0 {
		return 0, nil
	}
	if len(p.carry) == 0 && !p.ended {
		n := (len(dst) + 3) / 4
		if n > 2048 {
			n = 2048
		}
		// Reuse decoder buffers across reads. The decode pipe owns this source
		// and consumes carry before the next fill.
		if cap(p.scratch) < n {
			p.scratch = make([][2]float64, n)
		}
		if cap(p.pcmBuffer) < n*bytesPerFrame {
			p.pcmBuffer = make([]byte, n*bytesPerFrame)
		}
		samples := p.scratch[:n]
		count, ok := p.stream.Stream(samples)
		p.carry = p.pcmBuffer[:count*bytesPerFrame]
		volume := math.Float64frombits(p.volume.Load())
		var normal *loudness.Normalizer
		if p.normalize.Load() {
			if p.loudness == nil {
				p.loudness = loudness.New(sampleRate)
			}
			normal = p.loudness
		}
		for i := 0; i < count; i++ {
			if !p.samplesTaken && len(p.samples) < sampleRate*3 {
				p.samples = append(p.samples, float32((samples[i][0]+samples[i][1])*0.5))
			}
			// Short fades prevent clicks at the beginning and end of a track.
			gain := volume
			if normal != nil {
				gain *= normal.Gain(samples[i][0], samples[i][1])
			}
			if p.frames < sampleRate/2 {
				gain *= float64(p.frames) / float64(sampleRate/2)
			}
			if remaining := p.length - p.frames; p.network == nil && p.length > 0 && remaining < sampleRate/2 {
				gain *= math.Max(0, float64(remaining)/float64(sampleRate/2))
			}
			for channel := 0; channel < 2; channel++ {
				v := math.Max(-1, math.Min(1, samples[i][channel]*gain))
				binary.LittleEndian.PutUint16(p.carry[i*4+channel*2:], uint16(int16(v*32767)))
			}
			p.frames++
		}
		if !ok || count == 0 {
			p.ended = true
			p.decodeErr = p.stream.Err()
			if p.decodeErr == nil && p.network != nil {
				p.decodeErr = p.network.failure()
				// Catalogue duration can be wrong or the response truncated.
				// Never publish a short stream as a complete cached track.
				if p.decodeErr == nil && p.frames < int64(online.MinimumTrackSeconds*sampleRate) {
					p.decodeErr = errShortRemoteAudio
					p.network.discard()
				}
			}
		}
	}
	n := copy(dst, p.carry)
	p.carry = p.carry[n:]
	if !p.samplesTaken && (len(p.samples) >= sampleRate*3 || p.ended) {
		p.samplesTaken = true
		samples := p.samples
		p.samples = nil
		p.sampleData.Store(&samples)
	}
	p.publish()
	if n == 0 && p.ended {
		if p.decodeErr != nil {
			return 0, p.decodeErr
		}
		return 0, io.EOF
	}
	return n, nil
}

func (p *pcmSource) takeSamples() []float32 {
	if data := p.sampleData.Swap(nil); data != nil {
		return *data
	}
	return nil
}

func (p *pcmSource) setVolume(v float64) {
	p.volume.Store(math.Float64bits(max(0, min(1, v))))
}

func (p *pcmSource) Seek(offset int64, whence int) (int64, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.network != nil {
		return 0, errors.New("stream is not seekable until cached")
	}
	frame := offset / bytesPerFrame
	switch whence {
	case io.SeekStart:
	case io.SeekCurrent:
		frame += p.frames - int64((len(p.carry)+3)/4)
	case io.SeekEnd:
		frame += p.length
	default:
		return 0, errors.New("invalid seek origin")
	}
	if frame < 0 {
		frame = 0
	}
	if frame > p.length {
		frame = p.length
	}
	original := int(float64(frame) * float64(p.format.SampleRate) / sampleRate)
	if err := p.decoder.Seek(original); err != nil {
		return 0, err
	}
	p.frames = int64(float64(original) * sampleRate / float64(p.format.SampleRate))
	p.resetStream()
	p.publish()
	return p.frames * bytesPerFrame, nil
}

// Publish under the decoder lock. UI reads never wait for decoding.
func (p *pcmSource) publish() {
	info := &pcmTelemetry{
		position: float64(p.frames*bytesPerFrame-int64(len(p.carry))) / (sampleRate * bytesPerFrame),
		duration: float64(p.length) / sampleRate,
		ended:    p.ended && len(p.carry) == 0,
	}
	p.telemetry.Store(info)
}

func (p *pcmSource) info() (position, duration float64, ended bool) {
	if info := p.telemetry.Load(); info != nil {
		return info.position, info.duration, info.ended
	}
	return
}
