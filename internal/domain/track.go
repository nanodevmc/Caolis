package domain

import (
	"regexp"
	"strings"
	"time"
)

var artistSeparator = regexp.MustCompile(`(?i)\s+(?:feat\.?|ft\.?|featuring|×|&|/)\s+|[,;]\s*`)

// ArtistNames returns distinct, clickable credits in their original order.
func ArtistNames(t Track) []string {
	names := t.Artists
	if len(names) == 0 {
		names = artistSeparator.Split(t.Artist, -1)
	}
	var result []string
	seen := make(map[string]bool, len(names))
	for _, name := range names {
		name = strings.TrimSpace(name)
		key := strings.ToLower(name)
		if key != "" && !seen[key] {
			seen[key] = true
			result = append(result, name)
		}
	}
	return result
}

func ArtistMatches(t Track, name string) bool {
	name = strings.TrimSpace(name)
	if name == "" {
		return false
	}
	if strings.EqualFold(strings.TrimSpace(t.Artist), name) {
		return true
	}
	for _, artist := range ArtistNames(t) {
		if strings.EqualFold(artist, name) {
			return true
		}
	}
	// Some providers join credits with an unspaced slash. Keep the original
	// spelling for display, since names such as AC/DC also contain a slash.
	for _, artist := range strings.Split(t.Artist, "/") {
		if strings.EqualFold(strings.TrimSpace(artist), name) {
			return true
		}
	}
	if len(t.Artists) > 0 {
		for _, artist := range artistSeparator.Split(t.Artist, -1) {
			if strings.EqualFold(strings.TrimSpace(artist), name) {
				return true
			}
		}
	}
	return false
}

// Track is the common representation used by the local library, player, and
// online provider adapters. Path is kept in the Go process and never sent to
// the frontend.
type Track struct {
	ID              string    `json:"id"`
	Title           string    `json:"title"`
	Artist          string    `json:"artist"`
	Artists         []string  `json:"artists,omitempty"`
	Album           string    `json:"album"`
	Genre           string    `json:"genre"`
	Language        string    `json:"language"`
	DurationSeconds int       `json:"durationSeconds"`
	Source          string    `json:"source"`
	ArtworkURL      string    `json:"artworkUrl"`
	StreamURL       string    `json:"streamUrl,omitempty"`
	Preview         bool      `json:"preview,omitempty"`
	PageURL         string    `json:"pageUrl,omitempty"`
	LicenseURL      string    `json:"licenseUrl,omitempty"`
	AddedAt         time.Time `json:"addedAt"`
	Path            string    `json:"-"`
	Artwork         []byte    `json:"-"`
	ArtworkType     string    `json:"-"`
	ArtworkPath     string    `json:"-"`
	Liked           bool      `json:"liked"`
	Disliked        bool      `json:"disliked,omitempty"`
	PlayCount       int       `json:"playCount"`
	SkipCount       int       `json:"skipCount"`
	AudioFeatures   []float32 `json:"audioFeatures,omitempty"`
}
