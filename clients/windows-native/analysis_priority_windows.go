//go:build windows

package main

import (
	"runtime"
	"syscall"

	"github.com/nanodevmc/caolis/internal/audiofeatures"
	"golang.org/x/sys/windows"
)

var (
	kernel32Analysis    = syscall.NewLazyDLL("kernel32.dll")
	getAnalysisPriority = kernel32Analysis.NewProc("GetThreadPriority")
	setAnalysisPriority = kernel32Analysis.NewProc("SetThreadPriority")
)

// Keep spectral analysis below playback priority on its own OS thread.
func extractBackgroundFeatures(samples []float32) []float32 {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	thread, err := windows.GetCurrentThread()
	if err == nil && getAnalysisPriority.Find() == nil && setAnalysisPriority.Find() == nil {
		previous, _, _ := getAnalysisPriority.Call(uintptr(thread))
		if int32(previous) != 0x7fffffff {
			// THREAD_PRIORITY_BELOW_NORMAL
			if ok, _, _ := setAnalysisPriority.Call(uintptr(thread), uintptr(^uint32(0))); ok != 0 {
				defer setAnalysisPriority.Call(uintptr(thread), previous)
			}
		}
	}
	return audiofeatures.Extract(samples, sampleRate)
}
