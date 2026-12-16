package domain

import "time"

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
