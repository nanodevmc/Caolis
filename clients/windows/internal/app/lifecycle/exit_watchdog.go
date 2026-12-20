package lifecycle

import (
	"sync"
	"time"
)

// ExitWatchdog bounds shutdown if an audio driver or disk operation hangs.
// Normal shutdown still saves state and releases resources first.
type ExitWatchdog struct {
	delay                 time.Duration
	exit                  func(int)
	done                  chan struct{}
	startOnce, finishOnce sync.Once
}

func NewExitWatchdog(delay time.Duration, exit func(int)) *ExitWatchdog {
	return &ExitWatchdog{delay: delay, exit: exit, done: make(chan struct{})}
}

func (w *ExitWatchdog) Start() {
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

func (w *ExitWatchdog) Finish() {
	if w != nil {
		w.finishOnce.Do(func() { close(w.done) })
	}
}
