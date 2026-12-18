package main

import (
	"testing"
	"time"
)

func TestExitWatchdog(t *testing.T) {
	t.Run("normal shutdown", func(t *testing.T) {
		exited := make(chan int, 1)
		w := newExitWatchdog(50*time.Millisecond, func(code int) { exited <- code })
		w.start()
		w.finish()
		select {
		case code := <-exited:
			t.Fatalf("unexpected exit %d", code)
		case <-time.After(100 * time.Millisecond):
		}
	})
	t.Run("hung shutdown", func(t *testing.T) {
		exited := make(chan int, 1)
		w := newExitWatchdog(20*time.Millisecond, func(code int) { exited <- code })
		w.start()
		w.start()
		select {
		case code := <-exited:
			if code != 1 {
				t.Fatalf("exit code %d", code)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("watchdog did not fire")
		}
		w.finish()
	})
}
