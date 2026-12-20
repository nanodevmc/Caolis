package storage

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
)

// Copy an older Caolis data directory without changing the original files.
// Settings are copied last so an interrupted migration can be retried.
func PrepareDataDirectory(base string) (string, error) {
	root := filepath.Join(base, "Caolis")
	if err := os.MkdirAll(root, 0700); err != nil {
		return "", err
	}
	if _, err := os.Stat(filepath.Join(root, "settings.json")); err == nil {
		return root, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	entries, err := os.ReadDir(base)
	if err != nil {
		return "", err
	}
	var candidates []string
	for _, entry := range entries {
		if !entry.IsDir() || entry.Name() == "Caolis" || !strings.HasPrefix(entry.Name(), "Caolis") {
			continue
		}
		path := filepath.Join(base, entry.Name())
		data, err := os.ReadFile(filepath.Join(path, "settings.json"))
		if err != nil || len(data) > 16<<20 {
			continue
		}
		var settings map[string]json.RawMessage
		if json.Unmarshal(data, &settings) == nil && settings["musicFolders"] != nil && settings["quickActions"] != nil && settings["theme"] != nil && settings["language"] != nil {
			candidates = append(candidates, path)
		}
	}
	if len(candidates) != 1 {
		if len(candidates) > 1 {
			log.Print("multiple previous Caolis data directories found; keeping them unchanged")
		}
		return root, nil
	}
	for _, name := range []string{"listening.json", "session.json", "output-device.txt", "intro-complete", "seen-changelog-version.txt", "settings.json"} {
		if err := copyDataFile(filepath.Join(candidates[0], name), filepath.Join(root, name)); err != nil {
			return "", err
		}
	}
	return root, nil
}

func copyDataFile(source, dest string) error {
	in, err := os.Open(source)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dest, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if errors.Is(err, os.ErrExist) {
		return nil
	}
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(out, in)
	closeErr := out.Close()
	if copyErr != nil || closeErr != nil {
		_ = os.Remove(dest) // Only remove the partial file created above.
		return errors.Join(copyErr, closeErr)
	}
	return nil
}
