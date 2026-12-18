package online

import (
	"context"
	"strings"

	"github.com/nanodevmc/caolis/internal/domain"
)

// LookupArtwork searches metadata only. It never uses a preview as audio.
func (c *Catalog) LookupArtwork(ctx context.Context, title, artist, album string) string {
	title, artist = domain.TrackSearchTitle(title), strings.TrimSpace(artist)
	if catalogKey(title) == "" || catalogKey(artist) == "" || len([]rune(title+artist)) > 240 {
		return ""
	}
	query := artist + " " + title
	if tracks, err := c.searchITunes(ctx, query); err == nil {
		if art := matchingArtwork(tracks, title, artist, album); art != "" {
			return art
		}
	}
	if tracks, err := c.searchDeezer(ctx, query); err == nil {
		if art := matchingArtwork(tracks, title, artist, album); art != "" {
			return art
		}
	}
	if tracks, err := c.searchZaycev(ctx, query); err == nil {
		return matchingArtwork(tracks, title, artist, album)
	}
	return ""
}

func matchingArtwork(tracks []domain.Track, title, artist, album string) string {
	best, score := "", -1
	titleKey, artistKey, albumKey := catalogKey(domain.TrackSearchTitle(title)), catalogKey(artist), catalogKey(album)
	for _, track := range tracks {
		if track.ArtworkURL == "" || catalogKey(domain.TrackSearchTitle(track.Title)) != titleKey || catalogKey(track.Artist) != artistKey {
			continue
		}
		current := 0
		if albumKey != "" && catalogKey(track.Album) == albumKey {
			current++
		}
		if current > score {
			best, score = track.ArtworkURL, current
		}
	}
	return best
}
