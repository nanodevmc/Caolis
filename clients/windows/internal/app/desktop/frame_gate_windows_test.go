//go:build windows

package desktop

import (
	"sync"
	"testing"
)

func TestFrameGateCoalescesUntilFrameCompletes(t *testing.T) {
	var gate frameGate
	callbacks := make(chan func(), 100)
	schedule := func(f func()) { callbacks <- f }
	frames := 0
	frame := func() { frames++ }
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			gate.post(schedule, frame)
		}()
	}
	wg.Wait()
	if len(callbacks) != 1 {
		t.Fatalf("queued %d callbacks, want one", len(callbacks))
	}
	(<-callbacks)()
	if frames != 1 || !gate.post(schedule, frame) {
		t.Fatal("completed frame did not release the gate")
	}
	(<-callbacks)()
	if frames != 2 {
		t.Fatalf("ran %d frames, want two", frames)
	}
}
