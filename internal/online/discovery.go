package online

import (
	"context"
	"net/url"
	"strings"
	"sync"

	"github.com/nanodevmc/caolis/internal/domain"
)

// DiscoverArtists samples full playable tracks for a small set of artists and
// follows guest credits once. It reads only the first artist page per query.
func (c *Catalog) DiscoverArtists(ctx context.Context, seeds []string) []domain.Track {
	tracks := make([]domain.Track, 0)
	seenArtists, seenTracks := map[string]bool{}, map[string]bool{}
	var pending []string
	add := func(name string) {
		name = strings.TrimSpace(name)
		key := strings.ToLower(name)
		if len([]rune(name)) >= 2 && len([]rune(name)) <= 120 && !seenArtists[key] && len(seenArtists) < max(12, min(len(seeds)+3, 24)) {
			seenArtists[key] = true
			pending = append(pending, name)
		}
	}
	for _, seed := range seeds[:min(20, len(seeds))] {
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
				results[i] = c.artistSample(ctx, artist)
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
	return tracks
}

func (c *Catalog) artistSample(ctx context.Context, artist string) []domain.Track {
	address := endpointWithQuery(strings.TrimRight(c.zaycev, "/")+"/search.html", url.Values{"query_search": {artist}})
	body, state, err := c.zaycevPage(ctx, address)
	if err != nil {
		return nil
	}
	id, count := "", 0
	for candidate, info := range state.Props.State.Artist.Info {
		if zaycevID.MatchString(candidate) && strings.EqualFold(strings.TrimSpace(info.Name), artist) && (id == "" || info.TrackCount > count) {
			id, count = candidate, info.TrackCount
		}
	}
	if id != "" {
		body, state, err = c.zaycevPage(ctx, strings.TrimRight(c.zaycev, "/")+"/artist/"+id+".shtml")
		if err != nil {
			return nil
		}
	}
	return c.zaycevTracks(body, state, artist, 24)
}
