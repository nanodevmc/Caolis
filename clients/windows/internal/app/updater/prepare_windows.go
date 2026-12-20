//go:build windows

package updater

import (
	"context"
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"

	"github.com/nanodevmc/caolis/internal/releaseinfo"
)

//go:embed apply-update.ps1
var updateScript string

type Prepared struct {
	directory, installer, script, runningExe, hash string
}

func Prepare(ctx context.Context, release *releaseinfo.Release) (*Prepared, error) {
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
	u := &Prepared{directory: dir, installer: filepath.Join(dir, releaseinfo.WindowsInstallerName),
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

func (u *Prepared) Launch() error {
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass",
		"-File", u.script, "-Installer", u.installer, "-ExpectedHash", u.hash, "-RunningExe", u.runningExe)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x00000200}
	if err := cmd.Start(); err != nil {
		return err
	}
	_ = cmd.Process.Release()
	return nil
}

func (u *Prepared) Cleanup() {
	if u != nil {
		_ = os.RemoveAll(u.directory)
	}
}
