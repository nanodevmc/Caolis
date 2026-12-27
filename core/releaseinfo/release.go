// Package releaseinfo reads the shared release history and checks GitHub releases.
package releaseinfo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	caolis "github.com/nanodevmc/caolis"
)

const ReleasePage = caolis.ProjectURL + "/releases"
const latestAPI = "https://api.github.com/repos/" + caolis.Repository + "/releases/latest"

type Version [3]int

func ParseVersion(s string) (Version, error) {
	var v Version
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return v, errors.New("version must have three numeric components")
	}
	for i, part := range parts {
		if part == "" || len(part) > 1 && part[0] == '0' {
			return Version{}, errors.New("invalid version component")
		}
		for _, c := range part {
			if c < '0' || c > '9' {
				return Version{}, errors.New("invalid version component")
			}
		}
		n, err := strconv.Atoi(part)
		if err != nil || i == 0 && n > 2099 || i > 0 && n > 999 {
			// The same components must fit Android's integer versionCode.
			return Version{}, errors.New("version component out of range")
		}
		v[i] = n
	}
	return v, nil
}

func (v Version) NewerThan(other Version) bool {
	for i := range v {
		if v[i] != other[i] {
			return v[i] > other[i]
		}
	}
	return false
}

var heading = regexp.MustCompile(`^([0-9]+\.[0-9]+\.[0-9]+) \(([0-9]{2}\.[0-9]{2}\.[0-9]{4})\)$`)

// Section returns one complete version block, including its heading.
func Section(history, version string) (string, bool) {
	lines := strings.Split(strings.ReplaceAll(history, "\r\n", "\n"), "\n")
	start := -1
	for i, line := range lines {
		match := heading.FindStringSubmatch(strings.TrimSpace(line))
		if match == nil {
			continue
		}
		if start >= 0 {
			return strings.TrimSpace(strings.Join(lines[start:i], "\n")), true
		}
		if match[1] == version {
			start = i
		}
	}
	if start < 0 {
		return "", false
	}
	return strings.TrimSpace(strings.Join(lines[start:], "\n")), true
}

// Notes returns the requested language from the current version block.
func Notes(history, version, language string) string {
	section, ok := Section(history, version)
	if !ok {
		return ""
	}
	label := "En:"
	if language == "ru" {
		label = "Ru:"
	}
	var lines []string
	active := false
	for _, line := range strings.Split(section, "\n")[1:] {
		switch strings.TrimSpace(line) {
		case "Ru:", "En:":
			active = strings.TrimSpace(line) == label
		default:
			if active && strings.TrimSpace(line) != "" {
				lines = append(lines, strings.TrimSpace(line))
			}
		}
	}
	return strings.Join(lines, "\n")
}

func Validate() error {
	v := caolis.Version()
	if _, err := ParseVersion(v); err != nil {
		return err
	}
	section, ok := Section(caolis.Changelog, v)
	if !ok {
		return fmt.Errorf("changelog has no section for %s", v)
	}
	match := heading.FindStringSubmatch(strings.Split(section, "\n")[0])
	if _, err := time.Parse("02.01.2006", match[2]); err != nil {
		return fmt.Errorf("invalid changelog date: %w", err)
	}
	if Notes(caolis.Changelog, v, "ru") == "" || Notes(caolis.Changelog, v, "en") == "" {
		return errors.New("changelog requires Ru and En notes")
	}
	return nil
}

type Release struct {
	Version          string `json:"version"`
	URL              string `json:"url"`
	Notes            string `json:"notes"`
	WindowsInstaller *Asset `json:"windowsInstaller,omitempty"`
	AndroidAPK       *Asset `json:"androidApk,omitempty"`
}

type Asset struct {
	Name   string `json:"name"`
	URL    string `json:"url"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

func Check(ctx context.Context) (*Release, error) {
	return check(ctx, http.DefaultClient, latestAPI, caolis.Version())
}

func check(ctx context.Context, client *http.Client, endpoint, current string) (*Release, error) {
	installed, err := ParseVersion(current)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "Caolis/"+current)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return nil, nil // No published stable release yet.
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("release check: HTTP %d", resp.StatusCode)
	}
	var data struct {
		Tag        string `json:"tag_name"`
		Body       string `json:"body"`
		Draft      bool   `json:"draft"`
		Prerelease bool   `json:"prerelease"`
		Assets     []struct {
			Name   string `json:"name"`
			URL    string `json:"browser_download_url"`
			Size   int64  `json:"size"`
			Digest string `json:"digest"`
			State  string `json:"state"`
		} `json:"assets"`
	}
	const limit = 128 << 10
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil || len(body) > limit {
		return nil, errors.New("invalid release response size")
	}
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, err
	}
	if data.Draft || data.Prerelease || !strings.HasPrefix(data.Tag, "v") {
		return nil, nil
	}
	version := strings.TrimPrefix(data.Tag, "v")
	latest, err := ParseVersion(version)
	if err != nil {
		return nil, fmt.Errorf("invalid release tag: %w", err)
	}
	if !latest.NewerThan(installed) {
		return nil, nil
	}
	result := &Release{Version: version, URL: ReleasePage + "/tag/" + data.Tag, Notes: strings.TrimSpace(data.Body)}
	for _, entry := range data.Assets {
		asset := Asset{Name: entry.Name, URL: entry.URL, Size: entry.Size, SHA256: strings.TrimPrefix(entry.Digest, "sha256:")}
		if entry.State != "uploaded" || !strings.HasPrefix(entry.Digest, "sha256:") || !asset.Valid(version) {
			continue
		}
		switch asset.Name {
		case WindowsInstallerName:
			result.WindowsInstaller = &asset
		case AndroidAPKName:
			result.AndroidAPK = &asset
		}
	}
	return result, nil
}
