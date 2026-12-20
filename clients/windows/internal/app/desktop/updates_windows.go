//go:build windows

package desktop

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	caolis "github.com/nanodevmc/caolis"

	"github.com/nanodevmc/caolis/internal/releaseinfo"
	"github.com/nanodevmc/caolis/windows/internal/app/localize"
)

const updateInterval = 15 * time.Minute

func (d *desktop) showNewChangelog() {
	path := filepath.Join(d.m.Root, "seen-changelog-version.txt")
	seen, _ := os.ReadFile(path)
	if strings.TrimSpace(string(seen)) == caolis.Version() || releaseinfo.Notes(caolis.Changelog, caolis.Version(), "en") == "" {
		return
	}
	d.m.GoPage("changelog")
	if err := os.WriteFile(path, []byte(caolis.Version()), 0600); err != nil {
		log.Printf("save changelog state: %v", err)
	}
}

func (d *desktop) checkUpdates() {
	if d.updateBusy || d.exiting {
		return
	}
	d.updateBusy = true
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		release, err := releaseinfo.Check(ctx)
		select {
		case <-d.stop:
			return
		default:
		}
		d.main.window.Synchronize(func() {
			if d.exiting {
				return
			}
			d.updateBusy = false
			lang := d.m.Settings.SnapshotPreferences().Language
			if err != nil {
				log.Printf("update check: %v", err)
				d.updateStatus = localize.Translate("updateUnavailable", lang)
			} else if release == nil {
				d.updateRelease = nil
				d.updateStatus = localize.Translate("upToDate", lang)
			} else {
				newRelease := d.updateRelease == nil || d.updateRelease.Version != release.Version
				d.updateRelease = release
				d.updateStatus = ""
				if newRelease && d.tray != nil {
					_ = d.tray.ShowInfo("Caolis", localize.Translate("updateAvailable", lang)+" "+release.Version)
				}
			}
			if d.m.Page == "updates" || d.m.Page == "settings" {
				d.refresh()
			}
		})
	}()
}
