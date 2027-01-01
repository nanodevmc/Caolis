package online

import (
	"context"
	"net/url"
	"strings"
	"sync"

	"github.com/nanodevmc/caolis/core/domain"
)

// DiscoverArtists samples open-licensed catalogs and follows guest credits once.
// The bounded worker pool keeps discovery from competing with playback.
func (c *Catalog) DiscoverArtists(ctx context.Context, seeds []string) []domain.Track {
	var tracks []domain.Track
	chartResults := make(chan []domain.Track, 1)
	if ctx.Err() == nil && c.audius != "" {
		go func() {
			values := url.Values{"time": {"week"}, "limit": {"20"}, "app_name": {"Caolis"}}
			address := endpointWithQuery(strings.TrimRight(c.audius, "/")+"/tracks/trending", values)
			chart, _ := c.audiusEndpointTracks(ctx, address, true)
			chartResults <- chart
		}()
	} else {
		chartResults <- nil
	}
	seenArtists, seenTracks := map[string]bool{}, map[string]bool{}
	var pending []string
	add := func(name string) {
		name = strings.TrimSpace(name)
		key := strings.ToLower(name)
		if len([]rune(name)) >= 2 && len([]rune(name)) <= 120 && !seenArtists[key] && len(seenArtists) < 12 {
			seenArtists[key] = true
			pending = append(pending, name)
		}
	}
	for _, seed := range seeds[:min(8, len(seeds))] {
		add(seed)
	}
	for len(pending) > 0 && ctx.Err() == nil {
		batch := pending
		pending = nil
		results := make([][]domain.Track, len(batch))
		var workers sync.WaitGroup
		limit := make(chan struct{}, 3)
		for i, artist := range batch {
			workers.Add(1)
			go func(i int, artist string) {
				defer workers.Done()
				select {
				case limit <- struct{}{}:
					defer func() { <-limit }()
				case <-ctx.Done():
					return
				}
				results[i] = c.openArtistSample(ctx, artist, i < 2)
			}(i, artist)
		}
		workers.Wait()
		for _, result := range results {
			for _, track := range result {
				if !seenTracks[track.ID] {
					seenTracks[track.ID] = true
					tracks = append(tracks, track)
				}
				for _, name := range domain.ArtistNames(track) {
					add(name)
				}
			}
		}
	}
	// A small open-licensed chart sample introduces artists outside the seed
	// graph, including when the listener has only one artist in their library.
	select {
	case chart := <-chartResults:
		for _, track := range fullTracks(chart) {
			if !seenTracks[track.ID] {
				seenTracks[track.ID] = true
				tracks = append(tracks, track)
			}
		}
	case <-ctx.Done():
	}
	return tracks
}

func (c *Catalog) openArtistSample(ctx context.Context, artist string, includeArchive bool) []domain.Track {
	var result []domain.Track
	appendMatches := func(tracks []domain.Track) {
		for _, track := range fullTracks(tracks) {
			if domain.ArtistMatches(track, artist) {
				result = append(result, track)
			}
		}
	}
	// Each service can fail independently. Never replace a full track with a preview.
	if tracks, err := c.audiusTracks(ctx, artist, true); err == nil {
		appendMatches(tracks)
	}
	if ctx.Err() == nil {
		if tracks, err := c.searchCommons(ctx, artist); err == nil {
			appendMatches(tracks)
		}
	}
	if includeArchive && ctx.Err() == nil && c.archive != nil {
		if tracks, err := c.archive.Search(ctx, artist); err == nil {
			for _, track := range tracks {
				if openLicense(track.LicenseURL) {
					appendMatches([]domain.Track{track})
				}
			}
		}
	}
	return result
}
