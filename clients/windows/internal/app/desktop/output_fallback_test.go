package desktop

import (
	"github.com/nanodevmc/caolis/windows/internal/app/audiodevice"
	"testing"
)

func TestAvailableOutputFallback(t *testing.T) {
	devices := []audiodevice.Device{{ID: "headset", Name: "Headset"}}
	if AvailableOutput("headset", devices) != "headset" || AvailableOutput("offline", devices) != "" {
		t.Fatal("device fallback")
	}
}
