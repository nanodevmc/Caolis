package domain

import (
	"regexp"
	"strings"
	"time"
	"unicode"
)

var artistSeparator = regexp.MustCompile(`(?i)\s+(?:feat\.?|ft\.?|featuring|×|x|&|/)\s+|[,;]\s*`)

// CleanArtistSlashes replaces a slash between letters or digits with a space.
// Slashes without a letter or digit on both sides are removed.
func CleanArtistSlashes(value string) string {
	runes := []rune(value)
	var result strings.Builder
	isWord := func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }
	for i, r := range runes {
		if r == '/' || r == '\\' {
			if i > 0 && i+1 < len(runes) && isWord(runes[i-1]) && isWord(runes[i+1]) {
				result.WriteByte(' ')
			}
			continue
		}
		result.WriteRune(r)
	}
	return result.String()
}

// CleanTrackArtists retains separate credits when a provider joins them with slashes.
func CleanTrackArtists(t Track) Track {
	if !strings.ContainsAny(t.Artist, `/\`) && len(t.Artists) == 0 {
		return t
	}
	names := ArtistNames(t)
	if len(t.Artists) > 0 || len(names) > 1 {
		t.Artists = make([]string, len(names))
		for i, name := range names {
			t.Artists[i] = CleanArtistSlashes(name)
		}
	}
	t.Artist = CleanArtistSlashes(t.Artist)
	return t
}

// ArtistNames returns distinct, clickable credits in their original order.
func ArtistNames(t Track) []string {
	names := t.Artists
	if len(names) == 0 {
		names = nil // Do not write into a caller's empty slice capacity.
		for _, credit := range artistSeparator.Split(t.Artist, -1) {
			names = append(names, splitCompactCredit(credit)...)
		}
	}
	var result []string
	seen := make(map[string]bool, len(names))
	for _, name := range names {
		name = strings.TrimSpace(name)
		key := MetadataKey(name)
		if key != "" && !seen[key] {
			seen[key] = true
			result = append(result, name)
		}
	}
	return result
}

// Some catalogues join separate credits with an unspaced slash. Keep short
// names such as AC/DC intact when the separator is ambiguous.
func splitCompactCredit(credit string) []string {
	parts := strings.FieldsFunc(credit, func(r rune) bool { return r == '/' || r == '\\' })
	if len(parts) < 2 {
		return []string{credit}
	}
	for i, part := range parts {
		parts[i] = strings.TrimSpace(part)
		letters := 0
		for _, r := range parts[i] {
			if unicode.IsLetter(r) || unicode.IsNumber(r) {
				letters++
			}
		}
		if letters < 3 {
			return []string{credit}
		}
	}
	return parts
}

func ArtistMatches(t Track, name string) bool {
	name = CleanArtistSlashes(strings.TrimSpace(name))
	if name == "" {
		return false
	}
	if strings.EqualFold(CleanArtistSlashes(strings.TrimSpace(t.Artist)), name) {
		return true
	}
	for _, artist := range ArtistNames(t) {
		if strings.EqualFold(CleanArtistSlashes(artist), name) {
			return true
		}
	}
	// Some providers join credits with an unspaced slash. Keep the original
	// spelling for display, since names such as AC/DC also contain a slash.
	for _, artist := range strings.FieldsFunc(t.Artist, func(r rune) bool { return r == '/' || r == '\\' }) {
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
// online provider adapters. Path stays in the Go process.
type Track struct {
	ExplorationOnly bool      `json:"explorationOnly,omitempty"`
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
