//go:build windows

package main

import (
	"context"
	_ "embed"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	"github.com/nanodevmc/caolis/internal/releaseinfo"
)

//go:embed apply-update.ps1
var updateScript string

type preparedUpdate struct {
	directory, installer, script, runningExe, hash string
}

func prepareUpdate(ctx context.Context, release *releaseinfo.Release) (*preparedUpdate, error) {
	if release == nil || release.WindowsInstaller == nil ||
		release.WindowsInstaller.Name != releaseinfo.WindowsInstallerName ||
		!release.WindowsInstaller.Valid(release.Version) {
		return nil, fmt.Errorf("no verified Windows installer")
	}
	running, err := os.Executable()
	if err != nil {
		return nil, err
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return nil, err
	}
	base := filepath.Join(cache, "Caolis", "updates")
	if err = os.MkdirAll(base, 0700); err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp(base, "update-")
	if err != nil {
		return nil, err
	}
	ok := false
	defer func() {
		if !ok {
			_ = os.RemoveAll(dir)
		}
	}()
	u := &preparedUpdate{directory: dir, installer: filepath.Join(dir, releaseinfo.WindowsInstallerName),
		script: filepath.Join(dir, "apply-update.ps1"), runningExe: running, hash: release.WindowsInstaller.SHA256}
	if err = releaseinfo.DownloadAsset(ctx, release.Version, *release.WindowsInstaller, u.installer); err != nil {
		return nil, err
	}
	if err = os.WriteFile(u.script, []byte(updateScript), 0600); err != nil {
		return nil, err
	}
	ok = true
	return u, nil
}

func (u *preparedUpdate) launch() error {
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass",
		"-File", u.script, "-Installer", u.installer, "-ExpectedHash", u.hash, "-RunningExe", u.runningExe)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x00000200}
	if err := cmd.Start(); err != nil {
		return err
	}
	_ = cmd.Process.Release()
	return nil
}

func (d *desktop) installUpdate() {
	if d.updateBusy || d.exiting || d.updateRelease == nil || d.updateRelease.WindowsInstaller == nil {
		return
	}
	release := *d.updateRelease
	d.updateBusy = true
	d.updateStatus = tr("downloadingUpdate", d.m.settings.SnapshotPreferences().Language)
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
		update, err := prepareUpdate(ctx, &release)
		select {
		case <-d.stop:
			if update != nil {
				_ = os.RemoveAll(update.directory)
			}
			return
		default:
		}
		d.main.window.Synchronize(func() {
			if d.exiting {
				if update != nil {
					_ = os.RemoveAll(update.directory)
				}
				return
			}
			if err == nil {
				err = update.launch()
			}
			if err != nil {
				log.Printf("install update: %v", err)
				if update != nil {
					_ = os.RemoveAll(update.directory)
				}
				d.updateBusy = false
				d.updateStatus = tr("installUpdateFailed", d.m.settings.SnapshotPreferences().Language)
				d.refresh()
				return
			}
			d.quit()
		})
	}()
}
