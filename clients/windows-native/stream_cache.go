package main

import (
	"context"
	"errors"
	"io"
	"os"
	"sync"
	"time"
)

const maxAudioBytes int64 = 300 << 20

// cachedStream exposes a growing file as a non-seekable reader. The download
// runs independently of the audio decoder and the cache is published only
// after the entire response has been received.
type cachedStream struct {
	mu       sync.Mutex
	ready    *sync.Cond
	file     *os.File
	body     io.ReadCloser
	cancel   context.CancelFunc
	done     chan struct{}
	once     sync.Once
	tmp      string
	path     string
	size     int64
	offset   int64 // owned by the single decoder reader
	finished bool
	aborted  bool
	complete bool
	err      error
}

func newCachedStream(body io.ReadCloser, cancel context.CancelFunc, dir, path string) (*cachedStream, error) {
	f, err := os.CreateTemp(dir, "stream-*.part")
	if err != nil {
		cancel()
		_ = body.Close()
		return nil, err
	}
	s := &cachedStream{file: f, body: body, cancel: cancel, done: make(chan struct{}), tmp: f.Name(), path: path}
	s.ready = sync.NewCond(&s.mu)
	go s.download()
	return s, nil
}

func (s *cachedStream) download() {
	defer close(s.done)
	defer s.body.Close()
	buf := make([]byte, 32<<10)
	var finalErr error
	for {
		timeout := time.AfterFunc(20*time.Second, s.cancel)
		n, readErr := s.body.Read(buf)
		timeout.Stop()
		if n > 0 {
			s.mu.Lock()
			offset := s.size
			s.mu.Unlock()
			if offset+int64(n) > maxAudioBytes {
				finalErr = errors.New("audio exceeds cache size limit")
				break
			}
			written, err := s.file.WriteAt(buf[:n], offset)
			if err != nil || written != n {
				if err == nil {
					err = io.ErrShortWrite
				}
				finalErr = err
				break
			}
			s.mu.Lock()
			s.size += int64(n)
			s.ready.Broadcast()
			s.mu.Unlock()
		}
		if readErr != nil {
			if readErr != io.EOF {
				finalErr = readErr
			}
			break
		}
	}
	s.mu.Lock()
	s.finished = true
	s.complete = finalErr == nil && !s.aborted && s.size > 0
	s.err = finalErr
	s.ready.Broadcast()
	s.mu.Unlock()
}

func (s *cachedStream) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	s.mu.Lock()
	for s.offset >= s.size && !s.finished {
		s.ready.Wait()
	}
	available := s.size - s.offset
	err := s.err
	s.mu.Unlock()
	if available <= 0 {
		if err != nil {
			return 0, err
		}
		return 0, io.EOF
	}
	n, err := s.file.ReadAt(p[:min(int64(len(p)), available)], s.offset)
	s.offset += int64(n)
	return n, err
}

func (s *cachedStream) abort() {
	s.mu.Lock()
	if !s.finished {
		s.aborted = true
	}
	s.mu.Unlock()
	s.cancel()
	_ = s.body.Close()
}

func (s *cachedStream) failure() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.err
}

func (s *cachedStream) discard() {
	s.mu.Lock()
	s.aborted, s.complete = true, false
	s.mu.Unlock()
}

func (s *cachedStream) Close() error {
	s.once.Do(func() {
		s.abort()
		<-s.done
		_ = s.file.Close()
		s.mu.Lock()
		complete := s.complete
		s.mu.Unlock()
		if complete {
			if err := os.Rename(s.tmp, s.path); err != nil {
				_ = os.Remove(s.tmp)
			}
		} else {
			_ = os.Remove(s.tmp)
		}
	})
	return nil
}
