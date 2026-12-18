//go:build windows

package main

import (
	"fmt"
	"os"
	"testing"
	"time"
)

func TestDesktopInstanceActivatesExistingWindow(t *testing.T) {
	name := fmt.Sprintf(`Local\Caolis.Test.%d.%d`, os.Getpid(), time.Now().UnixNano())
	first, primary, err := acquireDesktopInstance(name)
	if err != nil || !primary {
		t.Fatalf("first instance: primary=%v err=%v", primary, err)
	}
	defer first.close()
	// Signal before the listener starts to cover a second launch during startup.
	second, primary, err := acquireDesktopInstance(name)
	if err != nil || primary || second != nil {
		t.Fatalf("second instance: primary=%v err=%v", primary, err)
	}
	activated := make(chan struct{}, 1)
	first.listen(func() { activated <- struct{}{} })
	select {
	case <-activated:
	case <-time.After(2 * time.Second):
		t.Fatal("activation signal was lost")
	}
}
