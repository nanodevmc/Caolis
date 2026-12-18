package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/internal/netcache"
	"github.com/nanodevmc/caolis/internal/online"
)

var (
	zaycevHTTP         = netcache.NewClient(15 * time.Second)
	zaycevStatePattern = regexp.MustCompile(`(?s)<script[^>]*id="__NEXT_DATA__"[^>]*>(.*?)</script>`)
	zaycevPageTrack    = regexp.MustCompile(`/pages/[0-9]+/([0-9]+)\.shtml`)
	zaycevPageNumber   = regexp.MustCompile(`tracks-page=([0-9]+)`)
	zaycevNumericID    = regexp.MustCompile(`^[0-9]{1,16}$`)
)

type zaycevPage struct {
	Props struct {
		State struct {
			Artist struct {
				Info map[string]struct {
					Name       string `json:"name"`
					TrackCount int    `json:"trackCount"`
				} `json:"info"`
			} `json:"artist"`
			Playlist struct {
				Info map[string]struct {
					Title    string `json:"track"`
					Artist   string `json:"artistName"`
					Duration string `json:"duration"`
					Artwork  string `json:"imageJpg"`
					Enabled  *bool  `json:"playbackEnabled"`
					Blocked  bool   `json:"notAvailable"`
				} `json:"info"`
			} `json:"playlist"`
		} `json:"initialReduxState"`
	} `json:"props"`
}

func fetchZaycevPage(ctx context.Context, address string) (zaycevPage, string, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	var page zaycevPage
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return page, "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; Caolis/0.1)")
	resp, err := zaycevHTTP.Do(req)
	if err != nil {
		return page, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return page, "", fmt.Errorf("Zaycev HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 6<<20))
	if err != nil {
		return page, "", err
	}
	match := zaycevStatePattern.FindSubmatch(body)
	if len(match) != 2 {
		return page, "", fmt.Errorf("Zaycev page data unavailable")
	}
	if err := json.Unmarshal(match[1], &page); err != nil {
		return page, "", err
	}
	return page, string(body), nil
}

// Zaycev search returns only its first ten tracks. The artist page has a
// separate paginated list, including collaborations.
func searchZaycevArtist(ctx context.Context, base, name string) ([]domain.Track, bool, error) {
	tracks, found, err := searchZaycevArtistPages(ctx, base, name, nil)
	if !found {
		tracks = nil
	}
	return tracks, found, err
}

// onPage receives each completed artist page immediately and may run on
// multiple goroutines. Without an exact artist, return the search page tracks.
func searchZaycevArtistPages(ctx context.Context, base, name string, onPage func([]domain.Track)) ([]domain.Track, bool, error) {
	base = strings.TrimRight(base, "/")
	search, searchHTML, err := fetchZaycevPage(ctx, base+"/search.html?"+url.Values{"query_search": {name}}.Encode())
	if err != nil {
		return nil, false, err
	}
	id, count := "", 0
	for candidate, artist := range search.Props.State.Artist.Info {
		if zaycevNumericID.MatchString(candidate) && strings.EqualFold(strings.TrimSpace(artist.Name), strings.TrimSpace(name)) && artist.TrackCount > count {
			id, count = candidate, artist.TrackCount
		}
	}
	if id == "" {
		return zaycevPageTracks(base, "", search, searchHTML), false, nil
	}
	address := base + "/artist/" + id + ".shtml"
	first, html, err := fetchZaycevPage(ctx, address)
	if err != nil {
		return nil, true, err
	}
	pageSize := max(1, len(first.Props.State.Playlist.Info))
	pages := 1
	if count > 0 {
		pages = 1 + (count-1)/pageSize
	}
	for _, match := range zaycevPageNumber.FindAllStringSubmatch(html, -1) {
		if n, err := strconv.Atoi(match[1]); err == nil {
			pages = max(pages, n)
		}
	}
	// Bound concurrent requests and malformed page counts.
	pages = min(pages, 100)
	type result struct {
		tracks []domain.Track
		err    error
	}
	results := make([]result, pages)
	results[0].tracks = zaycevPageTracks(base, name, first, html)
	if onPage != nil {
		onPage(results[0].tracks)
	}
	var wg sync.WaitGroup
	limit := make(chan struct{}, 4)
	for i := 1; i < pages; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			select {
			case limit <- struct{}{}:
				defer func() { <-limit }()
			case <-ctx.Done():
				results[i].err = ctx.Err()
				return
			}
			p, h, err := fetchZaycevPage(ctx, address+"?tracks-page="+strconv.Itoa(i+1))
			if err != nil {
				results[i].err = err
				return
			}
			results[i].tracks = zaycevPageTracks(base, name, p, h)
			if onPage != nil {
				onPage(results[i].tracks)
			}
		}(i)
	}
	wg.Wait()
	var tracks []domain.Track
	seen := map[string]bool{}
	for _, result := range results {
		if result.err != nil {
			continue
		}
		for _, track := range result.tracks {
			if !seen[track.ID] {
				tracks = append(tracks, track)
				seen[track.ID] = true
			}
		}
	}
	return tracks, true, nil
}

func zaycevPageTracks(base, name string, page zaycevPage, html string) []domain.Track {
	var tracks []domain.Track
	seen := make(map[string]bool)
	for _, match := range zaycevPageTrack.FindAllStringSubmatch(html, -1) {
		id := match[1]
		item, ok := page.Props.State.Playlist.Info[id]
		if !ok || seen[id] || item.Blocked || (item.Enabled != nil && !*item.Enabled) || strings.TrimSpace(item.Title) == "" {
			continue
		}
		seconds := 0
		for _, part := range strings.Split(item.Duration, ":") {
			n, _ := strconv.Atoi(part)
			seconds = seconds*60 + n
		}
		if seconds > 0 && seconds < online.MinimumTrackSeconds {
			continue
		}
		art := item.Artwork
		if u, err := url.Parse(art); err != nil || u.Scheme != "https" {
			art = ""
		}
		track := domain.Track{ID: "zaycev-" + id, Title: item.Title, Artist: item.Artist,
			DurationSeconds: seconds, Source: "Zaycev.net", ArtworkURL: art,
			PageURL: base + match[0], StreamURL: online.ZaycevStreamURI(id)}
		if name == "" || artistMatches(track, name) {
			tracks = append(tracks, track)
			seen[id] = true
			if name == "" && len(tracks) >= 50 {
				break
			}
		}
	}
	return tracks
}
