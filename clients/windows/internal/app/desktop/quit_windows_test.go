//go:build windows

package desktop

import (
	model "github.com/nanodevmc/caolis/windows/internal/app/model"
)

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/lxn/walk"

	"github.com/nanodevmc/caolis/internal/player"
	"github.com/nanodevmc/caolis/windows/internal/app/lifecycle"
	"github.com/nanodevmc/caolis/windows/internal/app/storage"
)

type shutdownBlockedStore struct {
	started, release chan struct{}
}

func (s *shutdownBlockedStore) Save(player.Session) error {
	close(s.started)
	<-s.release
	return nil
}

func (s *shutdownBlockedStore) SavePosition(string, float64) error { return nil }

func TestShutdownDoesNotBlockTheUIOnDiskWrites(t *testing.T) {
	m, err := model.NewModel(t.TempDir(), func(f func()) { f() }, func() {})
	if err != nil {
		t.Fatal(err)
	}
	store := &shutdownBlockedStore{started: make(chan struct{}), release: make(chan struct{})}
	m.SessionWriter = storage.NewSessionWriter(store)
	d := &desktop{m: m, stop: make(chan struct{})}
	created := make(chan (<-chan struct{}), 1)
	go func() { created <- d.startShutdown() }()
	var done <-chan struct{}
	select {
	case done = <-created:
	case <-time.After(5 * time.Second):
		close(store.release)
		t.Fatal("starting shutdown blocked on disk")
	}
	select {
	case <-store.started:
	case <-time.After(5 * time.Second):
		close(store.release)
		t.Fatal("final session write did not start")
	}
	select {
	case <-done:
		t.Fatal("shutdown finished before the final write")
	default:
	}
	close(store.release)
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("shutdown did not finish")
	}
}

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
		m, err := model.NewModel(root, window.Synchronize, func() {})
		if err != nil {
			t.Fatal(err)
		}
		guard := lifecycle.NewExitWatchdog(10*time.Second, os.Exit)
		defer guard.Finish()
		d := &desktop{main: &surface{window: window}, m: m, stop: make(chan struct{}), exitGuard: guard}
		window.Closing().Attach(func(cancel *bool, _ walk.CloseReason) { d.handleMainClosing(cancel) })
		window.Synchronize(d.quit)
		window.Run()
		if !d.exiting {
			t.Fatal("quit did not start shutdown")
		}
		d.shutdown()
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
