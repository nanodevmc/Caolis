//go:build windows

package main

import (
	"encoding/binary"
	"errors"
	"io"
	"math"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"github.com/gen2brain/malgo"
)

const (
	decodeChunkSize = 8192
	decodeQueueSize = 48
	prebufferChunks = 4
	rebufferChunks  = 12
	// Give the shared-mode audio endpoint time to survive scheduler delays.
	devicePeriodMS = 80
)

var performanceCounter = syscall.NewLazyDLL("kernel32.dll").NewProc("QueryPerformanceCounter")
var performanceFrequency = func() int64 {
	var frequency int64
	proc := syscall.NewLazyDLL("kernel32.dll").NewProc("QueryPerformanceFrequency")
	if ok, _, _ := proc.Call(uintptr(unsafe.Pointer(&frequency))); ok == 0 {
		return 0
	}
	return frequency
}()

func audioClock() int64 {
	if performanceFrequency == 0 {
		return time.Now().UnixNano()
	}
	var counter int64
	performanceCounter.Call(uintptr(unsafe.Pointer(&counter)))
	return counter
}

func audioElapsedNS(start int64) int64 {
	delta := max(int64(0), audioClock()-start)
	if performanceFrequency == 0 {
		return delta
	}
	return int64(float64(delta) * float64(time.Second) / float64(performanceFrequency))
}

// Decoding and disk access happen outside the real-time device callback.
type decodePipe struct {
	chunks    chan []byte
	free      chan []byte
	cancel    chan struct{}
	done      chan struct{}
	err       error // published by closing chunks
	maxReadNS atomic.Int64
}

func recordMaximum(dst *atomic.Int64, n int64) {
	for old := dst.Load(); n > old; old = dst.Load() {
		if dst.CompareAndSwap(old, n) {
			return
		}
	}
}

func newDecodePipe(source *pcmSource) *decodePipe {
	p := &decodePipe{chunks: make(chan []byte, decodeQueueSize), free: make(chan []byte, decodeQueueSize+2), cancel: make(chan struct{}), done: make(chan struct{})}
	go func() {
		defer close(p.done)
		defer close(p.chunks)
		// Decode ahead on a separate thread. The device callback never decodes.
		defer lockThreadPriority(1)()
		for {
			var buf []byte
			select {
			case buf = <-p.free:
			default:
				buf = make([]byte, decodeChunkSize)
			}
			started := audioClock()
			n, err := source.Read(buf)
			recordMaximum(&p.maxReadNS, audioElapsedNS(started))
			if n > 0 {
				select {
				case p.chunks <- buf[:n]:
				case <-p.cancel:
					return
				}
			}
			if n == 0 && err == nil {
				err = io.ErrNoProgress
			}
			if err != nil {
				if !errors.Is(err, io.EOF) {
					p.err = err
				}
				return
			}
		}
	}()
	return p
}
func (p *decodePipe) recycle(buf []byte) {
	if p.free != nil && cap(buf) == decodeChunkSize {
		select {
		case p.free <- buf[:decodeChunkSize]:
		default:
		}
	}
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
	currentBuffer           []byte
	buffering               bool
	rebuffering             bool
	position                int64
	playing, ended          bool
	failure                 error
	selected                string
	levels                  [64]float64
	levelIndex, levelFrames int
	underruns               uint64
	maxCallbackNS           atomic.Int64
	volumeTarget            atomic.Uint64
	gain                    outputGain
}

// Volume is applied to the device buffer after decoding. Buffered audio must
// respond to a slider change immediately, including already decoded samples.
type outputGain struct {
	current, target, step float64
	remaining             int
	initialized           bool
}

func (g *outputGain) apply(pcm []byte, target float64) {
	if !g.initialized {
		g.current, g.target, g.initialized = target, target, true
	} else if target != g.target {
		g.target = target
		g.remaining = sampleRate / 200 // 5 ms ramp avoids clicks.
		g.step = (target - g.current) / float64(g.remaining)
	}
	if g.current == 1 && g.remaining == 0 {
		return
	}
	for i := 0; i+3 < len(pcm); i += bytesPerFrame {
		if g.remaining > 0 {
			g.current += g.step
			g.remaining--
			if g.remaining == 0 {
				g.current = g.target
			}
		}
		for channel := 0; channel < 2; channel++ {
			b := pcm[i+channel*2:]
			sample := int16(binary.LittleEndian.Uint16(b))
			binary.LittleEndian.PutUint16(b, uint16(int16(float64(sample)*g.current)))
		}
	}
}

func (a *audioOutput) diagnostics() audioDiagnostics {
	if a == nil {
		return audioDiagnostics{}
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	d := audioDiagnostics{Underruns: a.underruns, MaxCallback: time.Duration(a.maxCallbackNS.Load())}
	if a.pipe != nil {
		d.Buffered = time.Duration((len(a.pipe.chunks)*decodeChunkSize+len(a.current))/bytesPerFrame) * time.Second / sampleRate
		d.MaxRead = time.Duration(a.pipe.maxReadNS.Load())
	}
	return d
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
	cfg.PeriodSizeInMilliseconds = devicePeriodMS
	cfg.Periods = 3
	// fill clears the output itself, including on pause and underrun.
	cfg.NoPreSilencedOutputBuffer = 1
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
	started := audioClock()
	defer func() { recordMaximum(&a.maxCallbackNS, audioElapsedNS(started)) }()
	clear(out)
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.playing || a.pipe == nil {
		return
	}
	target := 1.0
	if bits := a.volumeTarget.Load(); bits != 0 {
		target = math.Float64frombits(bits - 1)
	}
	if a.buffering {
		finished := false
		select {
		case <-a.pipe.done:
			finished = true
		default:
		}
		minimum := prebufferChunks
		if a.rebuffering {
			minimum = rebufferChunks
		}
		if len(a.pipe.chunks) < minimum && !finished {
			return
		}
		a.buffering, a.rebuffering = false, false
	}
	for len(out) > 0 {
		if len(a.current) == 0 {
			select {
			case chunk, ok := <-a.pipe.chunks:
				if !ok {
					a.ended = true
					a.failure = a.pipe.err
					return
				}
				a.current = chunk
				a.currentBuffer = chunk
			default:
				a.buffering, a.rebuffering = true, true
				a.underruns++
				return // underrun: emit silence without advancing the clock
			}
		}
		n := copy(out, a.current)
		a.gain.apply(out[:n], target)
		a.measure(out[:n])
		a.current = a.current[n:]
		if len(a.current) == 0 {
			a.pipe.recycle(a.currentBuffer)
			a.currentBuffer = nil
		}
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
	a.currentBuffer = nil
	a.buffering, a.rebuffering = false, false
	a.playing = false
	a.ended = false
	a.failure = nil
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

// Stop emitting samples before waiting for device or persistence cleanup.
func (a *audioOutput) silence() {
	a.mu.Lock()
	a.playing = false
	a.mu.Unlock()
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
	if pos > 0 && source.network == nil {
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
	a.buffering, a.rebuffering = true, false
	a.position = int64(pos*sampleRate) * bytesPerFrame
	a.playing = play
	a.mu.Unlock()
	return nil
}
func (a *audioOutput) setVolume(v float64) {
	if !math.IsNaN(v) {
		a.volumeTarget.Store(math.Float64bits(max(0, min(1, v))) + 1)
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
	if a.source.network != nil {
		return errors.New("stream is not seekable until cached")
	}
	a.mu.Lock()
	p := a.pipe
	previous := a.position
	a.pipe = nil
	a.current = nil
	a.currentBuffer = nil
	a.buffering, a.rebuffering = false, false
	a.ended = false
	a.failure = nil
	a.levels = [64]float64{}
	a.levelIndex, a.levelFrames = 0, 0
	a.mu.Unlock()
	p.close()
	pos, err := a.source.Seek(int64(seconds*sampleRate)*bytesPerFrame, io.SeekStart)
	if err != nil {
		// The decoder may have read ahead of the device. Restore the audible
		// position before rebuilding the pipe when a seek is rejected.
		if restored, restoreErr := a.source.Seek(previous, io.SeekStart); restoreErr == nil {
			previous = restored
		}
		p = newDecodePipe(a.source)
		a.mu.Lock()
		a.pipe = p
		a.buffering, a.rebuffering = true, false
		a.position = previous
		a.mu.Unlock()
		return err
	}
	p = newDecodePipe(a.source)
	a.mu.Lock()
	a.pipe = p
	a.buffering, a.rebuffering = true, false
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

func (a *audioOutput) takeFailure() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	err := a.failure
	a.failure = nil
	return err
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
func (a *audioOutput) selectDevice(id string, reopen bool) (string, bool, error) {
	a.deviceMu.Lock()
	defer a.deviceMu.Unlock()
	if a.context == nil {
		return "", false, errors.New("audio context closed")
	}
	selected, ready, err := switchOutputDevice(a.selected, a.device != nil, id, reopen, func() {
		_ = a.device.Stop()
		a.device.Uninit()
		a.device = nil
	}, a.openDevice)
	a.selected = selected
	return selected, ready, err
}

// Restore the previous output if a driver rejects a change. A failed restore
// remains retryable even when the requested device was the system default.
func switchOutputDevice(current string, active bool, target string, reopen bool, closeDevice func(), openDevice func(string) error) (string, bool, error) {
	if active && current == target && !reopen {
		return current, true, nil
	}
	if active {
		closeDevice()
	}
	if err := openDevice(target); err != nil {
		fallback := current
		if !active {
			fallback = ""
		}
		if fallback == target {
			return "", false, err
		}
		if restoreErr := openDevice(fallback); restoreErr != nil {
			return "", false, errors.Join(err, restoreErr)
		}
		return fallback, true, err
	}
	return target, true, nil
}
