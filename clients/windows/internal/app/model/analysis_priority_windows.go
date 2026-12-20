//go:build windows

package model

import (
	"runtime"
	"syscall"

	"golang.org/x/sys/windows"

	"github.com/nanodevmc/caolis/internal/audiofeatures"
)

var (
	kernel32Priority  = syscall.NewLazyDLL("kernel32.dll")
	getThreadPriority = kernel32Priority.NewProc("GetThreadPriority")
	setThreadPriority = kernel32Priority.NewProc("SetThreadPriority")
)

// Restore the priority before returning this OS thread to the Go scheduler.
func lockThreadPriority(priority int32) func() {
	runtime.LockOSThread()
	thread, err := windows.GetCurrentThread()
	var restore func()
	if err == nil && getThreadPriority.Find() == nil && setThreadPriority.Find() == nil {
		previous, _, _ := getThreadPriority.Call(uintptr(thread))
		if int32(previous) != 0x7fffffff {
			if ok, _, _ := setThreadPriority.Call(uintptr(thread), uintptr(uint32(priority))); ok != 0 {
				restore = func() { setThreadPriority.Call(uintptr(thread), previous) }
			}
		}
	}
	return func() {
		if restore != nil {
			restore()
		}
		runtime.UnlockOSThread()
	}
}

// Keep spectral analysis below playback priority on its own OS thread.
func extractBackgroundFeatures(samples []float32) []float32 {
	defer lockThreadPriority(-1)()
	return audiofeatures.Extract(samples, SampleRate)
}
