package main

import (
	"sync"
	"time"
)

// exitWatchdog bounds shutdown if an audio driver or disk operation hangs.
// Normal shutdown still saves state and releases resources first.
type exitWatchdog struct {
	delay                 time.Duration
	exit                  func(int)
	done                  chan struct{}
	startOnce, finishOnce sync.Once
}

func newExitWatchdog(delay time.Duration, exit func(int)) *exitWatchdog {
	return &exitWatchdog{delay: delay, exit: exit, done: make(chan struct{})}
}

func (w *exitWatchdog) start() {
	if w == nil {
		return
	}
	w.startOnce.Do(func() {
		go func() {
			timer := time.NewTimer(w.delay)
			defer timer.Stop()
			select {
			case <-w.done:
			case <-timer.C:
				w.exit(1)
			}
		}()
	})
}

func (w *exitWatchdog) finish() {
	if w != nil {
		w.finishOnce.Do(func() { close(w.done) })
	}
}
