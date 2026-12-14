package library

import (
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/nanodevmc/caolis/internal/domain"
)

type Catalog struct {
	mu     sync.RWMutex
	tracks map[string]domain.Track
}

func NewCatalog() *Catalog {
	return &Catalog{tracks: make(map[string]domain.Track)}
}

func (c *Catalog) Merge(tracks []domain.Track) []domain.Track {
	c.mu.Lock()
	for _, track := range tracks {
		c.tracks[track.ID] = track
	}
	c.mu.Unlock()
	return c.All()
}

func (c *Catalog) All() []domain.Track {
	c.mu.RLock()
	tracks := make([]domain.Track, 0, len(c.tracks))
	for _, track := range c.tracks {
		tracks = append(tracks, track)
	}
	c.mu.RUnlock()
	sort.Slice(tracks, func(i, j int) bool {
		if tracks[i].Artist != tracks[j].Artist {
			return strings.ToLower(tracks[i].Artist) < strings.ToLower(tracks[j].Artist)
		}
		return strings.ToLower(tracks[i].Title) < strings.ToLower(tracks[j].Title)
	})
	return tracks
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
		path, pathErr := filepath.Abs(filepath.Clean(track.Path))
		if pathErr != nil {
			continue
		}
		relative, relErr := filepath.Rel(root, path)
		if relErr == nil && (relative == "." || (relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator)))) {
			delete(c.tracks, id)
		}
	}
	c.mu.Unlock()
	return c.All()
}
