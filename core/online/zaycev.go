package online

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	caolis "github.com/nanodevmc/caolis"
	"github.com/nanodevmc/caolis/core/domain"
)

// Zaycev exposes metadata and lyrics in the public pages' Next.js state.
// Playback is left to the source site when no public stream URL is provided.
var nextData = regexp.MustCompile(`(?s)<script[^>]*id="__NEXT_DATA__"[^>]*>(.*?)</script>`)
var zaycevTrackPath = regexp.MustCompile(`/pages/[0-9]+/([0-9]+)\.shtml`)
var zaycevPageNumber = regexp.MustCompile(`tracks-page=([0-9]+)`)

type zaycevHTTPError int

func (e zaycevHTTPError) Error() string { return fmt.Sprintf("Zaycev returned HTTP %d", e) }

type zaycevTrack struct {
	Title           string `json:"track"`
	Artist          string `json:"artistName"`
	Duration        string `json:"duration"`
	Artwork         string `json:"imageJpg"`
	PlaybackEnabled *bool  `json:"playbackEnabled"`
	NotAvailable    bool   `json:"notAvailable"`
}

var zaycevID = regexp.MustCompile(`^[0-9]{1,16}$`)
var zaycevHash = regexp.MustCompile(`^[a-fA-F0-9]{8,128}$`)

// ZaycevStreamURI identifies a track for resolution at playback time.
func ZaycevStreamURI(id string) string { return "zaycev://track/" + id }

// ZaycevStreamID accepts only the internal track URI, never an arbitrary URL.
func ZaycevStreamID(uri string) (string, bool) {
	id := strings.TrimPrefix(uri, "zaycev://track/")
	return id, id != uri && zaycevID.MatchString(id)
}

// ResolveZaycevStream uses the same public playback requests as the site's player.
// The streaming URL is obtained on demand because it may expire.
func (c *Catalog) ResolveZaycevStream(ctx context.Context, id string) (string, error) {
	if !zaycevID.MatchString(id) {
		return "", fmt.Errorf("invalid Zaycev track ID")
	}
	base := strings.TrimRight(c.zaycev, "/") + "/api/external/track/"
	payload, _ := json.Marshal(struct {
		TrackIDs     []string `json:"trackIds"`
		Subscription any      `json:"subscription"`
	}{TrackIDs: []string{id}})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"filezmeta", bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", caolis.BrowserUserAgent())
	req.Header.Set("Referer", strings.TrimRight(c.zaycev, "/")+"/")
	resp, err := c.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("Zaycev playback metadata request: %w", err)
	}
	var metadata struct {
		Tracks []struct {
			ID        json.Number `json:"id"`
			Streaming string      `json:"streaming"`
		} `json:"tracks"`
	}
	err = decodeZaycevResponse(resp, &metadata)
	if err != nil {
		return "", fmt.Errorf("Zaycev playback metadata response: %w", err)
	}
	hash := ""
	for _, track := range metadata.Tracks {
		if track.ID.String() == id && zaycevHash.MatchString(track.Streaming) {
			hash = track.Streaming
			break
		}
	}
	if hash == "" {
		return "", fmt.Errorf("Zaycev playback is unavailable")
	}
	req, err = http.NewRequestWithContext(ctx, http.MethodGet, base+"play/"+hash, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", caolis.BrowserUserAgent())
	req.Header.Set("Referer", strings.TrimRight(c.zaycev, "/")+"/")
	resp, err = c.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("Zaycev playback URL request: %w", err)
	}
	var playback struct {
		URL string `json:"url"`
	}
	if err = decodeZaycevResponse(resp, &playback); err != nil {
		return "", fmt.Errorf("Zaycev playback URL response: %w", err)
	}
	u, err := url.Parse(playback.URL)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" ||
		!(u.Hostname() == "zaycev.net" || strings.HasSuffix(u.Hostname(), ".zaycev.net")) {
		return "", fmt.Errorf("invalid Zaycev audio URL")
	}
	return playback.URL, nil
}

func decodeZaycevResponse(resp *http.Response, target any) error {
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Zaycev returned HTTP %d", resp.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(target)
}

type zaycevState struct {
	Props struct {
		State struct {
			Artist struct {
				Info map[string]struct {
					Name       string `json:"name"`
					TrackCount int    `json:"trackCount"`
				} `json:"info"`
			} `json:"artist"`
			Playlist struct {
				Info map[string]zaycevTrack `json:"info"`
			} `json:"playlist"`
			Track struct {
				Info struct {
					Lyrics []string `json:"lyrics"`
				} `json:"info"`
			} `json:"track"`
		} `json:"initialReduxState"`
	} `json:"props"`
}

func (c *Catalog) zaycevPage(ctx context.Context, address string) ([]byte, zaycevState, error) {
	var state zaycevState
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, state, err
	}
	req.Header.Set("User-Agent", caolis.BrowserUserAgent())
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, state, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, state, zaycevHTTPError(resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, state, err
	}
	match := nextData.FindSubmatch(body)
	if len(match) != 2 {
		return nil, state, fmt.Errorf("Zaycev page data unavailable")
	}
	if err := json.Unmarshal(match[1], &state); err != nil {
		return nil, state, err
	}
	return body, state, nil
}

func (c *Catalog) searchZaycev(ctx context.Context, query string) ([]domain.Track, error) {
	tracks, _, err := c.SearchZaycevArtistPages(ctx, query, nil)
	return tracks, err
}

// Retry a transient page failure once. Missing or invalid pages return immediately.
func (c *Catalog) zaycevPageWithRetry(ctx context.Context, address string) ([]byte, zaycevState, error) {
	body, state, err := c.zaycevPage(ctx, address)
	if err == nil || ctx.Err() != nil {
		return body, state, err
	}
	var status zaycevHTTPError
	var requestErr *url.Error
	if !(errors.As(err, &status) && (status == http.StatusTooManyRequests || status >= 500) || errors.As(err, &requestErr)) {
		return body, state, err
	}
	timer := time.NewTimer(250 * time.Millisecond)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return nil, state, ctx.Err()
	case <-timer.C:
		return c.zaycevPage(ctx, address)
	}
}

// SearchZaycevArtistPages expands artist and collaboration pages. onPage may be
// called concurrently as pages arrive. Ordinary searches return their results directly.
func (c *Catalog) SearchZaycevArtistPages(ctx context.Context, query string, onPage func([]domain.Track)) ([]domain.Track, bool, error) {
	address := endpointWithQuery(strings.TrimRight(c.zaycev, "/")+"/search.html", url.Values{"query_search": {query}})
	body, state, err := c.zaycevPageWithRetry(ctx, address)
	if err != nil {
		return nil, false, err
	}
	type artistPage struct {
		id    string
		count int
		exact bool
	}
	var artists []artistPage
	for id, artist := range state.Props.State.Artist.Info {
		if zaycevID.MatchString(id) && domain.ArtistMatches(domain.Track{Artist: artist.Name}, query) {
			artists = append(artists, artistPage{id, artist.TrackCount, strings.EqualFold(strings.TrimSpace(artist.Name), strings.TrimSpace(query))})
		}
	}
	if len(artists) == 0 {
		return c.zaycevTracks(body, state, "", 50), false, nil
	}
	sort.Slice(artists, func(i, j int) bool {
		if artists[i].exact != artists[j].exact {
			return artists[i].exact
		}
		if artists[i].count != artists[j].count {
			return artists[i].count > artists[j].count
		}
		return artists[i].id < artists[j].id
	})
	artists = artists[:min(len(artists), 12)]
	var tracks []domain.Track
	seen := make(map[string]bool)
	var mu sync.Mutex
	var firstErr error
	budget := len(artists) // Bound the entire search to 100 artist pages.
	publish := func(page []domain.Track) {
		mu.Lock()
		var fresh []domain.Track
		for _, track := range page {
			if !seen[track.ID] {
				seen[track.ID] = true
				tracks = append(tracks, track)
				fresh = append(fresh, track)
			}
		}
		mu.Unlock()
		if onPage != nil && len(fresh) > 0 {
			onPage(fresh)
		}
	}
	// Search results include guest credits that may be absent from the main artist page.
	publish(c.zaycevTracks(body, state, query, 0))
	limit := make(chan struct{}, 4)
	fetch := func(address string) ([]byte, zaycevState, error) {
		select {
		case limit <- struct{}{}:
			defer func() { <-limit }()
		case <-ctx.Done():
			return nil, zaycevState{}, ctx.Err()
		}
		return c.zaycevPageWithRetry(ctx, address)
	}
	recordError := func(err error) {
		mu.Lock()
		if firstErr == nil {
			firstErr = err
		}
		mu.Unlock()
	}
	var wg sync.WaitGroup
	for _, artist := range artists {
		wg.Add(1)
		go func(artist artistPage) {
			defer wg.Done()
			base := strings.TrimRight(c.zaycev, "/") + "/artist/" + artist.id + ".shtml"
			body, state, err := fetch(base)
			if err != nil {
				recordError(err)
				return
			}
			publish(c.zaycevTracks(body, state, query, 0))
			pageSize := max(1, len(state.Props.State.Playlist.Info))
			pages := max(1, 1+(artist.count-1)/pageSize)
			for _, match := range zaycevPageNumber.FindAllSubmatch(body, -1) {
				if n, err := strconv.Atoi(string(match[1])); err == nil {
					pages = max(pages, n)
				}
			}
			mu.Lock()
			extra := min(max(0, pages-1), 100-budget)
			budget += extra
			mu.Unlock()
			var more sync.WaitGroup
			for page := 2; page <= extra+1; page++ {
				more.Add(1)
				go func(page int) {
					defer more.Done()
					body, state, err := fetch(base + "?tracks-page=" + strconv.Itoa(page))
					if err != nil {
						recordError(err)
						return
					}
					publish(c.zaycevTracks(body, state, query, 0))
				}(page)
			}
			more.Wait()
		}(artist)
	}
	wg.Wait()
	if err := ctx.Err(); err != nil {
		return tracks, true, err
	}
	return tracks, true, firstErr
}

func (c *Catalog) zaycevTracks(body []byte, state zaycevState, artist string, limit int) []domain.Track {
	seen := map[string]bool{}
	tracks := make([]domain.Track, 0, len(state.Props.State.Playlist.Info))
	add := func(id, path string) {
		item, ok := state.Props.State.Playlist.Info[id]
		if !ok || seen[id] || !zaycevID.MatchString(id) || strings.TrimSpace(item.Title) == "" || item.NotAvailable || (item.PlaybackEnabled != nil && !*item.PlaybackEnabled) {
			return
		}
		seen[id] = true
		duration := zaycevDuration(item.Duration)
		art := item.Artwork
		if u, err := url.Parse(art); err != nil || u.Scheme != "https" {
			art = ""
		}
		page := ""
		if path != "" {
			page = strings.TrimRight(c.zaycev, "/") + path
		}
		track := domain.Track{ID: "zaycev-" + id, Title: item.Title, Artist: item.Artist,
			DurationSeconds: duration, Source: "Zaycev.net", ArtworkURL: art, PageURL: page,
			StreamURL: ZaycevStreamURI(id)}
		if artist != "" && !domain.ArtistMatches(track, artist) || duration > 0 && duration < MinimumTrackSeconds {
			return
		}
		tracks = append(tracks, domain.CleanTrackArtists(track))
	}
	for _, path := range zaycevTrackPath.FindAllString(string(body), -1) {
		add(zaycevTrackPath.FindStringSubmatch(path)[1], path)
		if limit > 0 && len(tracks) >= limit {
			return tracks
		}
	}
	// Some pages include tracks in the page state before their links are
	// rendered. Keep those playable entries as well.
	ids := make([]string, 0, len(state.Props.State.Playlist.Info))
	for id := range state.Props.State.Playlist.Info {
		if !seen[id] {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	for _, id := range ids {
		add(id, "")
		if limit > 0 && len(tracks) >= limit {
			break
		}
	}
	return tracks
}

func zaycevDuration(value string) int {
	parts := strings.Split(value, ":")
	if len(parts) < 2 || len(parts) > 3 {
		return 0
	}
	seconds := 0
	for i, part := range parts {
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 || n > 1440 || i > 0 && n > 59 {
			return 0
		}
		seconds = seconds*60 + n
	}
	if seconds > 86400 {
		return 0
	}
	return seconds
}

// ZaycevLyrics reads only the text published on the matching public track page.
func (c *Catalog) ZaycevLyrics(ctx context.Context, page string) (string, error) {
	base, err := url.Parse(c.zaycev)
	if err != nil {
		return "", err
	}
	u, err := url.Parse(page)
	if err != nil || u.Scheme != base.Scheme || u.Host != base.Host || !zaycevTrackPath.MatchString(u.Path) || zaycevTrackPath.FindString(u.Path) != u.Path {
		return "", fmt.Errorf("invalid Zaycev track page")
	}
	_, state, err := c.zaycevPageWithRetry(ctx, page)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(strings.Join(state.Props.State.Track.Info.Lyrics, "\n")), nil
}
