//go:build windows

package main

import (
	"errors"
	"fmt"
	"sync"

	"golang.org/x/sys/windows"
)

const instanceName = `Local\Caolis.Desktop.v1`

// desktopInstance keeps a session-local mutex and an activation event alive.
type desktopInstance struct {
	mutex, event windows.Handle
	stop, done   chan struct{}
	stopOnce     sync.Once
}

func acquireDesktopInstance(name string) (*desktopInstance, bool, error) {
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
	return &desktopInstance{mutex: mutex, event: event}, true, nil
}

func (i *desktopInstance) listen(activate func()) {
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

func (i *desktopInstance) stopListening() {
	if i.stop != nil {
		i.stopOnce.Do(func() {
			close(i.stop)
			_ = windows.SetEvent(i.event)
			<-i.done
		})
	}
}

func (i *desktopInstance) close() {
	if i == nil {
		return
	}
	i.stopListening()
	_ = windows.CloseHandle(i.event)
	_ = windows.CloseHandle(i.mutex)
}
