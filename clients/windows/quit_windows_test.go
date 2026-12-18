//go:build windows

package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/lxn/walk"
)

// Run the hidden window in a separate process so this also catches a message
// loop or cleanup that prevents the executable from exiting.
func TestQuitExitsProcess(t *testing.T) {
	if os.Getenv("CAOLIS_TEST_QUIT_HELPER") == "1" {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		window, err := walk.NewMainWindow()
		if err != nil {
			t.Fatal(err)
		}
		defer window.Dispose()
		root := t.TempDir()
		m, err := newModel(root, window.Synchronize, func() {})
		if err != nil {
			t.Fatal(err)
		}
		guard := newExitWatchdog(10*time.Second, os.Exit)
		defer guard.finish()
		d := &desktop{main: &surface{window: window}, m: m, stop: make(chan struct{}), exitGuard: guard}
		window.Closing().Attach(func(cancel *bool, _ walk.CloseReason) { d.handleMainClosing(cancel) })
		window.Synchronize(d.quit)
		window.Run()
		if !d.exiting {
			t.Fatal("quit did not start shutdown")
		}
		if _, err := os.Stat(filepath.Join(root, "session.json")); err != nil {
			t.Fatalf("session not saved before exit: %v", err)
		}
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestQuitExitsProcess$")
	cmd.Env = append(os.Environ(), "CAOLIS_TEST_QUIT_HELPER=1")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("quit process: %v\n%s", err, output)
	}
}
