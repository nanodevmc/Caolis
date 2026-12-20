//go:build windows

package desktop

import (
	"context"
	"log"
	"time"

	"github.com/nanodevmc/caolis/windows/internal/app/localize"
	"github.com/nanodevmc/caolis/windows/internal/app/updater"
)

func (d *desktop) installUpdate() {
	if d.updateBusy || d.exiting || d.updateRelease == nil || d.updateRelease.WindowsInstaller == nil {
		return
	}
	release := *d.updateRelease
	d.updateBusy = true
	d.updateStatus = localize.Translate("downloadingUpdate", d.m.Settings.SnapshotPreferences().Language)
	d.refresh()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()
		go func() {
			select {
			case <-d.stop:
				cancel()
			case <-ctx.Done():
			}
		}()
		update, err := updater.Prepare(ctx, &release)
		select {
		case <-d.stop:
			if update != nil {
				update.Cleanup()
			}
			return
		default:
		}
		d.main.window.Synchronize(func() {
			if d.exiting {
				if update != nil {
					update.Cleanup()
				}
				return
			}
			if err == nil {
				err = update.Launch()
			}
			if err != nil {
				log.Printf("install update: %v", err)
				if update != nil {
					update.Cleanup()
				}
				d.updateBusy = false
				d.updateStatus = localize.Translate("installUpdateFailed", d.m.Settings.SnapshotPreferences().Language)
				d.refresh()
				return
			}
			d.quit()
		})
	}()
}
