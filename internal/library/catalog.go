package library

import (
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/nanodevmc/caolis/internal/domain"
)

type Catalog struct {
	mu     sync.RWMutex
	tracks map[string]domain.Track
	sorted []domain.Track
}

func NewCatalog() *Catalog {
	return &Catalog{tracks: make(map[string]domain.Track)}
}

func (c *Catalog) Merge(tracks []domain.Track) []domain.Track {
	c.mu.Lock()
	for _, track := range tracks {
		c.tracks[track.ID] = track
	}
	if len(tracks) > 0 {
		c.sorted = nil
	}
	c.mu.Unlock()
	return c.All()
}

func (c *Catalog) All() []domain.Track {
	c.mu.RLock()
	if c.sorted != nil {
		tracks := slices.Clone(c.sorted)
		c.mu.RUnlock()
		return tracks
	}
	c.mu.RUnlock()
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.sorted == nil {
		type entry struct {
			track         domain.Track
			artist, title string
		}
		entries := make([]entry, 0, len(c.tracks))
		for _, track := range c.tracks {
			entries = append(entries, entry{track, strings.ToLower(track.Artist), strings.ToLower(track.Title)})
		}
		sort.Slice(entries, func(i, j int) bool {
			if entries[i].artist != entries[j].artist {
				return entries[i].artist < entries[j].artist
			}
			if entries[i].title != entries[j].title {
				return entries[i].title < entries[j].title
			}
			return entries[i].track.ID < entries[j].track.ID
		})
		c.sorted = make([]domain.Track, len(entries))
		for i, entry := range entries {
			c.sorted[i] = entry.track
		}
	}
	return slices.Clone(c.sorted)
}

func (c *Catalog) Get(id string) (domain.Track, bool) {
	c.mu.RLock()
	track, ok := c.tracks[id]
	c.mu.RUnlock()
	return track, ok
}

func (c *Catalog) Update(id string, change func(*domain.Track)) (domain.Track, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	track, ok := c.tracks[id]
	if !ok {
		return domain.Track{}, false
	}
	change(&track)
	c.tracks[id] = track
	c.sorted = nil
	return track, true
}

func (c *Catalog) RemoveRoot(root string) []domain.Track {
	root, err := filepath.Abs(filepath.Clean(root))
	if err != nil {
		return c.All()
	}
	root = filepath.Clean(root)
	c.mu.Lock()
	for id, track := range c.tracks {
		// Online entries have no local path and must survive a library rescan.
		if track.Path == "" {
			continue
		}
		path, pathErr := filepath.Abs(filepath.Clean(track.Path))
		if pathErr != nil {
			continue
		}
		relative, relErr := filepath.Rel(root, path)
		if relErr == nil && (relative == "." || (relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator)))) {
			delete(c.tracks, id)
			c.sorted = nil
		}
	}
	c.mu.Unlock()
	return c.All()
}
