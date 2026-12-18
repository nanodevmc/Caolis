package library

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"

	"github.com/nanodevmc/caolis/internal/domain"
)

var supportedExtensions = map[string]struct{}{
	".aac": {}, ".aif": {}, ".aiff": {}, ".flac": {}, ".m4a": {},
	".mp3": {}, ".ogg": {}, ".opus": {}, ".wav": {}, ".wma": {},
}

// Scan indexes supported audio files without following symlinks. It keeps
// filenames usable even when a file has no embedded tags.
func Scan(ctx context.Context, root string) ([]domain.Track, error) {
	return scan(ctx, root, true)
}

// ScanWithDeferredArtwork indexes cover availability without keeping image
// bytes for every track in memory. ReadEmbeddedArtwork loads them on demand.
func ScanWithDeferredArtwork(ctx context.Context, root string) ([]domain.Track, error) {
	return scan(ctx, root, false)
}

func scan(ctx context.Context, root string, retainArtwork bool) ([]domain.Track, error) {
	root, err := filepath.Abs(filepath.Clean(root))
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(root)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, errors.New("music library path is not a directory")
	}

	tracks := make([]domain.Track, 0)
	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if walkErr != nil {
			if path == root {
				return walkErr
			}
			return nil
		}
		if entry.IsDir() {
			if path != root && strings.HasPrefix(entry.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.Type()&fs.ModeSymlink != 0 {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(entry.Name()))
		if _, ok := supportedExtensions[ext]; !ok {
			return nil
		}
		fileInfo, err := entry.Info()
		if err != nil || !fileInfo.Mode().IsRegular() {
			return nil
		}

		artist, title := splitFilename(strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name())))
		pathKey := strings.ToLower(filepath.Clean(path))
		hash := sha256.Sum256([]byte(pathKey))
		track := domain.Track{
			ID:      hex.EncodeToString(hash[:16]),
			Title:   title,
			Artist:  artist,
			Source:  "local",
			AddedAt: fileInfo.ModTime(),
			Path:    path,
		}
		tracks = append(tracks, track)
		return nil
	})
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	workers := runtime.GOMAXPROCS(0)
	if workers > 8 {
		workers = 8
	}
	if workers > len(tracks) {
		workers = len(tracks)
	}
	if workers > 0 {
		jobs := make(chan int)
		var group sync.WaitGroup
		group.Add(workers)
		for worker := 0; worker < workers; worker++ {
			go func() {
				defer group.Done()
				for index := range jobs {
					if ctx.Err() == nil {
						tracks[index] = readMetadata(tracks[index], retainArtwork)
					}
				}
			}()
		}
		for index := range tracks {
			if ctx.Err() != nil {
				break
			}
			jobs <- index
		}
		close(jobs)
		group.Wait()
		if err := ctx.Err(); err != nil {
			return nil, err
		}
	}

	sort.Slice(tracks, func(i, j int) bool {
		if tracks[i].Artist != tracks[j].Artist {
			return strings.ToLower(tracks[i].Artist) < strings.ToLower(tracks[j].Artist)
		}
		return strings.ToLower(tracks[i].Title) < strings.ToLower(tracks[j].Title)
	})
	return tracks, nil
}

func splitFilename(name string) (artist, title string) {
	parts := strings.SplitN(name, " - ", 2)
	if len(parts) == 2 {
		artist = strings.TrimSpace(parts[0])
		title = strings.TrimSpace(parts[1])
		if title != "" {
			return artist, title
		}
	}
	return "", strings.TrimSpace(name)
}
