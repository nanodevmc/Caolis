package storage

import (
	"errors"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/nanodevmc/caolis/internal/maintenance"
)

const cleanupHour = 12

// Run once per local day at noon, and catch up when the client was closed.
func nextCleanup(now time.Time, lastDay string) time.Time {
	loc := now.Location()
	y, m, d := now.Date()
	today := time.Date(y, m, d, 0, 0, 0, 0, loc)
	noon := time.Date(y, m, d, cleanupHour, 0, 0, 0, loc)
	day := today.Format(time.DateOnly)
	if lastDay == day {
		return noon.AddDate(0, 0, 1)
	}
	if lastDay == "" || lastDay < today.AddDate(0, 0, -1).Format(time.DateOnly) || !now.Before(noon) {
		return now
	}
	return noon
}

func RunTemporaryCleanup(stop <-chan struct{}, root, activeFontDir string) {
	marker := filepath.Join(root, "temp-cleanup-date.txt")
	for {
		data, _ := os.ReadFile(marker)
		now := time.Now()
		when := nextCleanup(now, strings.TrimSpace(string(data)))
		if delay := time.Until(when); delay > 0 {
			timer := time.NewTimer(delay)
			select {
			case <-stop:
				timer.Stop()
				return
			case <-timer.C:
			}
		}
		select {
		case <-stop:
			return
		default:
		}
		now = time.Now()
		err := cleanTemporaryData(root, os.TempDir(), activeFontDir, now)
		if err == nil {
			err = os.WriteFile(marker, []byte(now.Format(time.DateOnly)), 0600)
		}
		if err != nil {
			log.Printf("temporary cleanup: %v", err)
			select {
			case <-stop:
				return
			case <-time.After(time.Hour):
			}
		}
	}
}

func cleanTemporaryData(root, temp, activeFontDir string, now time.Time) error {
	var failures []error
	for _, dir := range []string{"audio-cache", "network-cache"} {
		if _, err := maintenance.CleanPartials(filepath.Join(root, dir), now); err != nil {
			failures = append(failures, err)
		}
	}
	for _, name := range []string{"settings.json.tmp", "listening.json.tmp", "session.json.tmp"} {
		path := filepath.Join(root, name)
		if info, err := os.Lstat(path); err == nil && info.Mode().IsRegular() && now.Sub(info.ModTime()) >= maintenance.TemporaryFileAge {
			if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
				failures = append(failures, err)
			}
		}
	}
	if err := cleanFontDirectories(temp, activeFontDir, now); err != nil {
		failures = append(failures, err)
	}
	return errors.Join(failures...)
}

// Remove only the two files written by the renderer, and only from old
// caolis-font-<number> directories. Never recurse or follow links.
func cleanFontDirectories(temp, active string, now time.Time) error {
	entries, err := os.ReadDir(temp)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var failures []error
	for _, entry := range entries {
		const prefix = "caolis-font-"
		name := entry.Name()
		if !entry.IsDir() || !strings.HasPrefix(name, prefix) {
			continue
		}
		suffix := strings.TrimPrefix(name, prefix)
		if suffix == "" || strings.Trim(suffix, "0123456789") != "" {
			continue
		}
		dir := filepath.Join(temp, name)
		if strings.EqualFold(filepath.Clean(dir), filepath.Clean(active)) {
			continue
		}
		info, err := entry.Info()
		if err != nil || !info.IsDir() || now.Sub(info.ModTime()) < time.Hour {
			continue
		}
		files, err := os.ReadDir(dir)
		if err != nil {
			failures = append(failures, err)
			continue
		}
		safe := true
		for _, file := range files {
			fi, err := file.Info()
			if err != nil || !fi.Mode().IsRegular() || (file.Name() != "MaterialIcons-Regular.ttf" && file.Name() != "caolis.ico") || now.Sub(fi.ModTime()) < time.Hour {
				safe = false
				break
			}
		}
		if !safe {
			continue
		}
		for _, file := range files {
			if err := os.Remove(filepath.Join(dir, file.Name())); err != nil && !errors.Is(err, os.ErrNotExist) {
				failures = append(failures, err)
			}
		}
		if err := os.Remove(dir); err != nil && !errors.Is(err, os.ErrNotExist) {
			failures = append(failures, err)
		}
	}
	return errors.Join(failures...)
}
