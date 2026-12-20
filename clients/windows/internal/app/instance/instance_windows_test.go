//go:build windows

package instance

import (
	"fmt"
	"os"
	"testing"
	"time"
)

func TestDesktopInstanceActivatesExistingWindow(t *testing.T) {
	name := fmt.Sprintf(`Local\Caolis.Test.%d.%d`, os.Getpid(), time.Now().UnixNano())
	first, primary, err := Acquire(name)
	if err != nil || !primary {
		t.Fatalf("first instance: primary=%v err=%v", primary, err)
	}
	defer first.Close()
	// Signal before the listener starts to cover a second launch during startup.
	second, primary, err := Acquire(name)
	if err != nil || primary || second != nil {
		t.Fatalf("second instance: primary=%v err=%v", primary, err)
	}
	activated := make(chan struct{}, 1)
	first.Listen(func() { activated <- struct{}{} })
	select {
	case <-activated:
	case <-time.After(2 * time.Second):
		t.Fatal("activation signal was lost")
	}
}
