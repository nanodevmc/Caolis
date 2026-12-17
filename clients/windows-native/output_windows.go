//go:build windows

package main

import (
	"encoding/binary"
	"errors"
	"io"
	"sync"
	"unsafe"

	"github.com/gen2brain/malgo"
)

// Decoding and disk access happen outside the real-time device callback.
type decodePipe struct {
	chunks chan []byte
	cancel chan struct{}
	done   chan struct{}
}

func newDecodePipe(source *pcmSource) *decodePipe {
	p := &decodePipe{chunks: make(chan []byte, 16), cancel: make(chan struct{}), done: make(chan struct{})}
	go func() {
		defer close(p.done)
		defer close(p.chunks)
		for {
			buf := make([]byte, 8192)
			n, err := source.Read(buf)
			if n > 0 {
				select {
				case p.chunks <- buf[:n]:
				case <-p.cancel:
					return
				}
			}
			if err != nil {
				return
			}
		}
	}()
	return p
}
func (p *decodePipe) close() {
	if p != nil {
		close(p.cancel)
		<-p.done
	}
}

type outputDevice struct {
	ID, Name string
	Default  bool
}
type audioOutput struct {
	mu, deviceMu            sync.Mutex
	context                 *malgo.AllocatedContext
	device                  *malgo.Device
	source                  *pcmSource // owned by the UI thread
	pipe                    *decodePipe
	current                 []byte
	position                int64
	playing, ended          bool
	selected                string
	levels                  [64]float64
	levelIndex, levelFrames int
}

func newAudioOutput() (*audioOutput, error) {
	ctx, err := malgo.InitContext(nil, malgo.ContextConfig{}, nil)
	if err != nil {
		return nil, err
	}
	a := &audioOutput{context: ctx}
	if err = a.openDevice(""); err != nil {
		_ = ctx.Uninit()
		ctx.Free()
		return nil, err
	}
	return a, nil
}
func (a *audioOutput) openDevice(id string) error {
	cfg := malgo.DefaultDeviceConfig(malgo.Playback)
	cfg.SampleRate = sampleRate
	cfg.Playback.Format = malgo.FormatS16
	cfg.Playback.Channels = 2
	cfg.PeriodSizeInMilliseconds = 20
	if id != "" {
		parsed, err := malgo.ParseDeviceID(id)
		if err != nil {
			return err
		}
		cfg.Playback.DeviceID = unsafe.Pointer(&parsed[0])
	}
	dev, err := malgo.InitDevice(a.context.Context, cfg, malgo.DeviceCallbacks{Data: func(out, in []byte, frames uint32) { a.fill(out) }})
	if err != nil {
		return err
	}
	if err = dev.Start(); err != nil {
		dev.Uninit()
		return err
	}
	a.device = dev
	a.selected = id
	return nil
}
func (a *audioOutput) fill(out []byte) {
	clear(out)
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.playing || a.pipe == nil {
		return
	}
	for len(out) > 0 {
		if len(a.current) == 0 {
			select {
			case chunk, ok := <-a.pipe.chunks:
				if !ok {
					a.ended = true
					return
				}
				a.current = chunk
			default:
				return // underrun: emit silence without advancing the clock
			}
		}
		n := copy(out, a.current)
		a.measure(a.current[:n])
		a.current = a.current[n:]
		out = out[n:]
		a.position += int64(n)
	}
}

// Measure samples sent to the device so the waveform follows playback.
func (a *audioOutput) measure(pcm []byte) {
	// Keep the waveform history short enough to follow individual beats.
	const framesPerLevel = sampleRate / 240
	for i := 0; i+3 < len(pcm); i += 16 {
		l := int(int16(binary.LittleEndian.Uint16(pcm[i:])))
		r := int(int16(binary.LittleEndian.Uint16(pcm[i+2:])))
		if l < 0 {
			l = -l
		}
		if r < 0 {
			r = -r
		}
		peak := float64(max(l, r)) / 32768
		if peak > a.levels[a.levelIndex] {
			a.levels[a.levelIndex] = peak
		}
		a.levelFrames += min(4, (len(pcm)-i)/bytesPerFrame)
		if a.levelFrames >= framesPerLevel {
			a.levelFrames -= framesPerLevel
			a.levelIndex = (a.levelIndex + 1) % len(a.levels)
			a.levels[a.levelIndex] = 0
		}
	}
}
func (a *audioOutput) stop() {
	a.mu.Lock()
	p := a.pipe
	a.pipe = nil
	a.current = nil
	a.playing = false
	a.ended = false
	a.levels = [64]float64{}
	a.levelIndex, a.levelFrames = 0, 0
	a.mu.Unlock()
	if a.source != nil {
		a.source.abort() // Unblock a decoder waiting for network data before joining it.
	}
	p.close()
	if a.source != nil {
		_ = a.source.decoder.Close()
		a.source = nil
	}
}
func (a *audioOutput) close() {
	a.stop()
	a.deviceMu.Lock()
	defer a.deviceMu.Unlock()
	if a.device != nil {
		_ = a.device.Stop()
		a.device.Uninit()
		a.device = nil
	}
	if a.context != nil {
		_ = a.context.Uninit()
		a.context.Free()
		a.context = nil
	}
}
func (a *audioOutput) start(source *pcmSource, pos, volume float64, play bool) error {
	a.stop()
	if pos > 0 {
		if _, err := source.Seek(int64(pos*sampleRate)*bytesPerFrame, io.SeekStart); err != nil {
			_ = source.decoder.Close()
			return err
		}
	}
	a.source = source
	a.setVolume(volume)
	p := newDecodePipe(source)
	a.mu.Lock()
	a.pipe = p
	a.position = int64(pos*sampleRate) * bytesPerFrame
	a.playing = play
	a.mu.Unlock()
	return nil
}
func (a *audioOutput) setVolume(v float64) {
	if a.source != nil {
		a.source.setVolume(v)
	}
}
func (a *audioOutput) toggle() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.pipe == nil {
		return false
	}
	a.playing = !a.playing
	return a.playing
}
func (a *audioOutput) seek(seconds float64) error {
	if a.source == nil {
		return errors.New("no track loaded")
	}
	a.mu.Lock()
	p := a.pipe
	a.pipe = nil
	a.current = nil
	a.ended = false
	a.levels = [64]float64{}
	a.levelIndex, a.levelFrames = 0, 0
	a.mu.Unlock()
	p.close()
	pos, err := a.source.Seek(int64(seconds*sampleRate)*bytesPerFrame, io.SeekStart)
	if err != nil {
		return err
	}
	p = newDecodePipe(a.source)
	a.mu.Lock()
	a.pipe = p
	a.position = pos
	a.mu.Unlock()
	return nil
}
func (a *audioOutput) status() (pos, duration float64, done bool, levels [64]float64) {
	if a.source == nil {
		return
	}
	_, duration, _ = a.source.info()
	a.mu.Lock()
	pos = float64(a.position) / (sampleRate * bytesPerFrame)
	done = a.ended && a.playing
	for i := range levels {
		levels[i] = a.levels[(a.levelIndex+1+i)%len(a.levels)]
	}
	a.mu.Unlock()
	return
}
func (a *audioOutput) devices() ([]outputDevice, error) {
	a.deviceMu.Lock()
	defer a.deviceMu.Unlock()
	if a.context == nil {
		return nil, errors.New("audio context closed")
	}
	list, err := a.context.Devices(malgo.Playback)
	if err != nil {
		return nil, err
	}
	result := make([]outputDevice, 0, len(list))
	for _, d := range list {
		result = append(result, outputDevice{d.ID.String(), d.Name(), d.IsDefault != 0})
	}
	return result, nil
}

// Device changes keep the decoder and playback position intact.
func (a *audioOutput) selectDevice(id string) error {
	a.deviceMu.Lock()
	defer a.deviceMu.Unlock()
	if a.context == nil {
		return errors.New("audio context closed")
	}
	if id == a.selected {
		return nil
	}
	old := a.selected
	if a.device != nil {
		_ = a.device.Stop()
		a.device.Uninit()
		a.device = nil
	}
	if err := a.openDevice(id); err != nil {
		_ = a.openDevice(old)
		return err
	}
	return nil
}
