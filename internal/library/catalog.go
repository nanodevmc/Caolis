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
	mu       sync.RWMutex
	tracks   map[string]domain.Track
	sorted   []domain.Track
	index    map[string]int // valid while sorted is populated
	revision uint64
}

func NewCatalog() *Catalog {
	return &Catalog{tracks: make(map[string]domain.Track)}
}

func (c *Catalog) Merge(tracks []domain.Track) []domain.Track {
	c.Upsert(tracks)
	return c.All()
}

// Upsert updates the catalog without materialising a sorted copy of the library.
func (c *Catalog) Upsert(tracks []domain.Track) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, track := range tracks {
		c.putLocked(track)
	}
}

func (c *Catalog) putLocked(track domain.Track) {
	track = domain.CleanTrackArtists(track)
	previous, exists := c.tracks[track.ID]
	c.tracks[track.ID] = track
	c.revision++
	if c.sorted == nil {
		return
	}
	if i, ok := c.index[track.ID]; exists && ok && previous.Artist == track.Artist && previous.Title == track.Title {
		c.sorted[i] = track
		return
	}
	c.sorted, c.index = nil, nil
}

// Revision changes whenever track data changes. Consumers can use it to
// invalidate derived indexes without sorting or copying the catalog.
func (c *Catalog) Revision() uint64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.revision
}

func (c *Catalog) Len() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.tracks)
}

func (c *Catalog) All() []domain.Track {
	c.mu.RLock()
	if c.sorted != nil {
		tracks := slices.Clone(c.sorted)
		c.mu.RUnlock()
		return tracks
	}
	revision := c.revision
	tracks := make([]domain.Track, 0, len(c.tracks))
	for _, track := range c.tracks {
		tracks = append(tracks, track)
	}
	c.mu.RUnlock()
	// Sorting a large library must not hold the catalog lock while the UI or
	// scanner needs to read or update individual tracks.
	type entry struct {
		track         domain.Track
		artist, title string
	}
	entries := make([]entry, len(tracks))
	for i, track := range tracks {
		entries[i] = entry{track, strings.ToLower(track.Artist), strings.ToLower(track.Title)}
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
	index := make(map[string]int, len(tracks))
	for i, entry := range entries {
		tracks[i] = entry.track
		index[entry.track.ID] = i
	}
	c.mu.Lock()
	if c.sorted == nil && c.revision == revision {
		c.sorted = slices.Clone(tracks)
		// A non-nil empty slice also marks an empty catalog as sorted.
		if c.sorted == nil {
			c.sorted = []domain.Track{}
		}
		c.index = index
	}
	c.mu.Unlock()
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
	track.ID = id // Updates cannot change the catalog key.
	c.putLocked(track)
	return track, true
}

// SetLikedIDs updates the catalog in one pass without sorting it first.
func (c *Catalog) SetLikedIDs(liked map[string]bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for id, track := range c.tracks {
		if track.Liked != liked[id] {
			track.Liked = liked[id]
			c.putLocked(track)
		}
	}
}

func (c *Catalog) RemoveRoot(root string) []domain.Track {
	c.ForgetRoot(root)
	return c.All()
}

// ForgetRoot removes local tracks without sorting the remaining catalog.
func (c *Catalog) ForgetRoot(root string) {
	root, err := filepath.Abs(filepath.Clean(root))
	if err != nil {
		return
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
			c.revision++
			c.sorted, c.index = nil, nil
		}
	}
	c.mu.Unlock()
}
