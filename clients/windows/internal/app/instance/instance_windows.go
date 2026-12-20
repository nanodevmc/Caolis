//go:build windows

package instance

import (
	"errors"
	"fmt"
	"sync"

	"golang.org/x/sys/windows"
)

const Name = `Local\Caolis.Desktop.v1`

// DesktopInstance keeps a session-local mutex and an activation event alive.
type DesktopInstance struct {
	mutex, event windows.Handle
	stop, done   chan struct{}
	stopOnce     sync.Once
}

func Acquire(name string) (*DesktopInstance, bool, error) {
	mutexName, err := windows.UTF16PtrFromString(name + ".mutex")
	if err != nil {
		return nil, false, err
	}
	eventName, err := windows.UTF16PtrFromString(name + ".activate")
	if err != nil {
		return nil, false, err
	}
	// Create the event first so a second launch can signal during startup.
	event, err := windows.CreateEvent(nil, 0, 0, eventName)
	if err != nil && !errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		return nil, false, fmt.Errorf("create activation event: %w", err)
	}
	mutex, err := windows.CreateMutex(nil, false, mutexName)
	if errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		defer windows.CloseHandle(event)
		defer windows.CloseHandle(mutex)
		return nil, false, windows.SetEvent(event)
	}
	if err != nil {
		_ = windows.CloseHandle(event)
		return nil, false, fmt.Errorf("create instance mutex: %w", err)
	}
	return &DesktopInstance{mutex: mutex, event: event}, true, nil
}

func (i *DesktopInstance) Listen(activate func()) {
	i.stop, i.done = make(chan struct{}), make(chan struct{})
	go func() {
		defer close(i.done)
		for {
			result, err := windows.WaitForSingleObject(i.event, 250)
			select {
			case <-i.stop:
				return
			default:
			}
			if err != nil {
				return
			}
			if result == windows.WAIT_OBJECT_0 {
				activate()
			}
		}
	}()
}

func (i *DesktopInstance) StopListening() {
	if i.stop != nil {
		i.stopOnce.Do(func() {
			close(i.stop)
			_ = windows.SetEvent(i.event)
			<-i.done
		})
	}
}

func (i *DesktopInstance) Close() {
	if i == nil {
		return
	}
	i.StopListening()
	_ = windows.CloseHandle(i.event)
	_ = windows.CloseHandle(i.mutex)
}
