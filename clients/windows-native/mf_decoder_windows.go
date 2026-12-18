//go:build windows && cgo

package main

/*
#cgo LDFLAGS: -lmfplat -lmfreadwrite -lmfuuid -lole32 -luuid
#include "mf_decoder_windows.h"
*/
import "C"

import (
	"encoding/binary"
	"errors"
	"fmt"
	"runtime"
	"sync"
	"syscall"
	"unsafe"

	"github.com/gopxl/beep/v2"
)

type mfCommand struct {
	op    string
	data  []byte
	ticks int64
}

type mfResult struct {
	n   int
	err error
}

// Media Foundation objects remain on their creating COM apartment. The worker
// only decodes files and never opens an audio output device.
type mfDecoder struct {
	mu                     sync.Mutex
	commands               chan mfCommand
	results                chan mfResult
	rate, channels, length int
	position               int
	buffer                 []byte
	err                    error
	closed                 bool
}

func mfError(operation string, hr C.int32_t) error {
	if hr >= 0 {
		return nil
	}
	return fmt.Errorf("Media Foundation %s failed (0x%08x)", operation, uint32(hr))
}

func newMFDecoder(path string) (*mfDecoder, error) {
	wide, err := syscall.UTF16FromString(path)
	if err != nil {
		return nil, err
	}
	type opened struct {
		rate, channels int
		duration       int64
		err            error
	}
	ready := make(chan opened, 1)
	d := &mfDecoder{commands: make(chan mfCommand), results: make(chan mfResult)}
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		var reader *C.caolis_mf_reader
		var rate, channels C.uint32_t
		var duration C.int64_t
		hr := C.caolis_mf_open((*C.uint16_t)(unsafe.Pointer(&wide[0])), &reader, &rate, &channels, &duration)
		runtime.KeepAlive(wide)
		if err := mfError("open", hr); err != nil {
			ready <- opened{err: err}
			return
		}
		ready <- opened{int(rate), int(channels), int64(duration), nil}
		for {
			cmd := <-d.commands
			switch cmd.op {
			case "read":
				var n C.uint32_t
				hr := C.caolis_mf_read(reader, (*C.uint8_t)(unsafe.Pointer(&cmd.data[0])), C.uint32_t(len(cmd.data)), &n)
				runtime.KeepAlive(cmd.data)
				d.results <- mfResult{n: int(n), err: mfError("read", hr)}
			case "seek":
				d.results <- mfResult{err: mfError("seek", C.caolis_mf_seek(reader, C.int64_t(cmd.ticks)))}
			case "close":
				C.caolis_mf_close(reader)
				d.results <- mfResult{}
				return
			}
		}
	}()
	info := <-ready
	if info.err != nil {
		return nil, info.err
	}
	d.rate, d.channels = info.rate, info.channels
	d.length = int(float64(info.duration) * float64(d.rate) / 10_000_000)
	return d, nil
}

func (d *mfDecoder) Stream(dst [][2]float64) (int, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed || d.err != nil || len(dst) == 0 {
		return 0, false
	}
	frames := min(len(dst), 4096)
	block := d.channels * 2
	if cap(d.buffer) < frames*block {
		d.buffer = make([]byte, frames*block)
	}
	buf := d.buffer[:frames*block]
	d.commands <- mfCommand{op: "read", data: buf}
	result := <-d.results
	if result.err != nil {
		d.err = result.err
		return 0, false
	}
	n := result.n / block
	for i := 0; i < n; i++ {
		sample := buf[i*block:]
		value := func(channel int) float64 {
			return float64(int16(binary.LittleEndian.Uint16(sample[channel*2:]))) / 32768
		}
		left, right := value(0), value(0)
		if d.channels > 1 {
			right = value(1)
		}
		// If stereo conversion is unavailable, mix additional channels at
		// reduced gain instead of discarding them.
		if d.channels > 2 {
			for ch := 2; ch < d.channels; ch++ {
				if ch == 2 {
					left += value(ch) * 0.5
					right += value(ch) * 0.5
				} else if ch%2 == 0 {
					left += value(ch) * 0.35
				} else {
					right += value(ch) * 0.35
				}
			}
			left, right = max(-1, min(1, left)), max(-1, min(1, right))
		}
		dst[i] = [2]float64{left, right}
	}
	d.position += n
	return n, n > 0
}

func (d *mfDecoder) Err() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.err
}

func (d *mfDecoder) Len() int { return d.length }

func (d *mfDecoder) Position() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.position
}

func (d *mfDecoder) Seek(frame int) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed {
		return errors.New("decoder is closed")
	}
	if frame < 0 || frame > d.length {
		return errors.New("seek outside audio")
	}
	ticks := int64(float64(frame) * 10_000_000 / float64(d.rate))
	d.commands <- mfCommand{op: "seek", ticks: ticks}
	result := <-d.results
	if result.err == nil {
		d.position, d.err = frame, nil
	}
	return result.err
}

func (d *mfDecoder) Close() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.closed {
		d.commands <- mfCommand{op: "close"}
		<-d.results
		d.closed = true
	}
	return nil
}

func openMediaFoundationPCM(path string) (*pcmSource, error) {
	d, err := newMFDecoder(path)
	if err != nil {
		return nil, err
	}
	p := &pcmSource{decoder: d, format: beep.Format{SampleRate: beep.SampleRate(d.rate), NumChannels: 2, Precision: 2}}
	p.setVolume(1)
	p.resetStream()
	p.publish()
	return p, nil
}
