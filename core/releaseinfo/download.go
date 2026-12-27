package releaseinfo

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	WindowsInstallerName = "Caolis-Setup.exe"
	AndroidAPKName       = "Caolis-Android.apk"
	maxAssetSize         = 512 << 20
)

// Valid accepts only the expected files from a numbered Caolis release.
func (a Asset) Valid(version string) bool {
	if _, err := ParseVersion(version); err != nil {
		return false
	}
	if a.Name != WindowsInstallerName && a.Name != AndroidAPKName {
		return false
	}
	digest, err := hex.DecodeString(a.SHA256)
	return err == nil && len(digest) == sha256.Size &&
		a.SHA256 == strings.ToLower(a.SHA256) && a.Size > 0 && a.Size <= maxAssetSize &&
		a.URL == ReleasePage+"/download/v"+version+"/"+a.Name
}

func allowedRedirect(u *url.URL) bool {
	if u.Scheme != "https" || u.User != nil || u.Port() != "" {
		return false
	}
	switch strings.ToLower(u.Hostname()) {
	case "github.com", "release-assets.githubusercontent.com", "objects.githubusercontent.com", "github-releases.githubusercontent.com":
		return true
	}
	return false
}

// DownloadAsset verifies the GitHub release digest before publishing the file.
func DownloadAsset(ctx context.Context, version string, asset Asset, destination string) error {
	if !asset.Valid(version) {
		return errors.New("invalid release asset")
	}
	client := &http.Client{
		Timeout: 10 * time.Minute,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 8 || !allowedRedirect(req.URL) {
				return errors.New("untrusted release redirect")
			}
			return nil
		},
	}
	return downloadAsset(ctx, client, asset, destination)
}

func downloadAsset(ctx context.Context, client *http.Client, asset Asset, destination string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, asset.URL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "Caolis-updater")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download: HTTP %d", resp.StatusCode)
	}
	if resp.ContentLength >= 0 && resp.ContentLength != asset.Size {
		return errors.New("download size mismatch")
	}
	f, err := os.CreateTemp(filepath.Dir(destination), ".caolis-update-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	hash := sha256.New()
	n, copyErr := io.Copy(io.MultiWriter(f, hash), io.LimitReader(resp.Body, asset.Size+1))
	closeErr := f.Close()
	if copyErr != nil {
		return copyErr
	}
	if closeErr != nil {
		return closeErr
	}
	if n != asset.Size || hex.EncodeToString(hash.Sum(nil)) != asset.SHA256 {
		return errors.New("download failed size or SHA-256 verification")
	}
	return os.Rename(f.Name(), destination)
}
