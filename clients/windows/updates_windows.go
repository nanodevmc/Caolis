//go:build windows

package main

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	caolis "github.com/nanodevmc/caolis"
	"github.com/nanodevmc/caolis/internal/releaseinfo"
)

const updateInterval = 15 * time.Minute

func (d *desktop) showNewChangelog() {
	path := filepath.Join(d.m.root, "seen-changelog-version.txt")
	seen, _ := os.ReadFile(path)
	if strings.TrimSpace(string(seen)) == caolis.Version() || releaseinfo.Notes(caolis.Changelog, caolis.Version(), "en") == "" {
		return
	}
	d.m.goPage("changelog")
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
			lang := d.m.settings.SnapshotPreferences().Language
			if err != nil {
				log.Printf("update check: %v", err)
				d.updateStatus = tr("updateUnavailable", lang)
			} else if release == nil {
				d.updateRelease = nil
				d.updateStatus = tr("upToDate", lang)
			} else {
				newRelease := d.updateRelease == nil || d.updateRelease.Version != release.Version
				d.updateRelease = release
				d.updateStatus = ""
				if newRelease && d.tray != nil {
					_ = d.tray.ShowInfo("Caolis", tr("updateAvailable", lang)+" "+release.Version)
				}
			}
			if d.m.page == "updates" || d.m.page == "settings" {
				d.refresh()
			}
		})
	}()
}

func releaseLines(text string) []string {
	var result []string
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		words := strings.Fields(line)
		if len(words) == 0 {
			continue
		}
		line = ""
		for _, word := range words {
			if line != "" && len([]rune(line+" "+word)) > 48 {
				result = append(result, line)
				line = ""
			}
			if line != "" {
				line += " "
			}
			line += word
		}
		if line != "" {
			result = append(result, line)
		}
	}
	return result
}
