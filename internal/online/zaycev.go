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
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/nanodevmc/caolis/internal/domain"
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
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; Caolis/0.1)")
	req.Header.Set("Referer", strings.TrimRight(c.zaycev, "/")+"/")
	resp, err := c.client.Do(req)
	if err != nil {
		return "", err
	}
	var metadata struct {
		Tracks []struct {
			ID        json.Number `json:"id"`
			Streaming string      `json:"streaming"`
		} `json:"tracks"`
	}
	err = decodeZaycevResponse(resp, &metadata)
	if err != nil {
		return "", err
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
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; Caolis/0.1)")
	req.Header.Set("Referer", strings.TrimRight(c.zaycev, "/")+"/")
	resp, err = c.client.Do(req)
	if err != nil {
		return "", err
	}
	var playback struct {
		URL string `json:"url"`
	}
	if err = decodeZaycevResponse(resp, &playback); err != nil {
		return "", err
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
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; Caolis/0.1; https://github.com/nanodevmc/Caolis)")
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

// Retry a transient page failure once. A missing page or invalid response
// should not hold up the remaining artist results.
func (c *Catalog) zaycevArtistPage(ctx context.Context, address string) ([]byte, zaycevState, error) {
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

// SearchZaycevArtistPages expands an exact artist search into its paginated
// track list. onPage may be called concurrently as pages arrive. A normal
// search returns its track results directly without calling onPage.
func (c *Catalog) SearchZaycevArtistPages(ctx context.Context, query string, onPage func([]domain.Track)) ([]domain.Track, bool, error) {
	address := endpointWithQuery(strings.TrimRight(c.zaycev, "/")+"/search.html", url.Values{"query_search": {query}})
	body, state, err := c.zaycevPage(ctx, address)
	if err != nil {
		return nil, false, err
	}
	id, count := "", 0
	for candidate, artist := range state.Props.State.Artist.Info {
		if zaycevID.MatchString(candidate) && strings.EqualFold(strings.TrimSpace(artist.Name), strings.TrimSpace(query)) && artist.TrackCount > count {
			id, count = candidate, artist.TrackCount
		}
	}
	if id == "" {
		return c.zaycevTracks(body, state, "", 50), false, nil
	}
	address = strings.TrimRight(c.zaycev, "/") + "/artist/" + id + ".shtml"
	body, state, err = c.zaycevPage(ctx, address)
	if err != nil {
		return nil, true, err
	}
	pageSize := max(1, len(state.Props.State.Playlist.Info))
	pages := max(1, 1+(count-1)/pageSize)
	for _, match := range zaycevPageNumber.FindAllSubmatch(body, -1) {
		if n, err := strconv.Atoi(string(match[1])); err == nil {
			pages = max(pages, n)
		}
	}
	pages = min(pages, 100)
	results := make([][]domain.Track, pages)
	pageErrors := make([]error, pages)
	results[0] = c.zaycevTracks(body, state, query, 0)
	if onPage != nil {
		onPage(results[0])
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
				return
			}
			body, state, err := c.zaycevArtistPage(ctx, address+"?tracks-page="+strconv.Itoa(i+1))
			if err != nil {
				pageErrors[i] = err
				return
			}
			results[i] = c.zaycevTracks(body, state, query, 0)
			if onPage != nil {
				onPage(results[i])
			}
		}(i)
	}
	wg.Wait()
	var tracks []domain.Track
	seen := make(map[string]bool)
	for _, page := range results {
		for _, track := range page {
			if !seen[track.ID] {
				seen[track.ID] = true
				tracks = append(tracks, track)
			}
		}
	}
	if err := ctx.Err(); err != nil {
		return tracks, true, err
	}
	for i, err := range pageErrors {
		if err != nil {
			return tracks, true, fmt.Errorf("Zaycev artist page %d: %w", i+1, err)
		}
	}
	return tracks, true, nil
}

func (c *Catalog) zaycevTracks(body []byte, state zaycevState, artist string, limit int) []domain.Track {
	seen := map[string]bool{}
	tracks := make([]domain.Track, 0, len(state.Props.State.Playlist.Info))
	for _, path := range zaycevTrackPath.FindAllString(string(body), -1) {
		id := zaycevTrackPath.FindStringSubmatch(path)[1]
		item, ok := state.Props.State.Playlist.Info[id]
		if !ok || seen[id] || !zaycevID.MatchString(id) || strings.TrimSpace(item.Title) == "" || item.NotAvailable || (item.PlaybackEnabled != nil && !*item.PlaybackEnabled) {
			continue
		}
		seen[id] = true
		duration := zaycevDuration(item.Duration)
		art := item.Artwork
		if u, err := url.Parse(art); err != nil || u.Scheme != "https" {
			art = ""
		}
		track := domain.Track{ID: "zaycev-" + id, Title: item.Title, Artist: item.Artist,
			DurationSeconds: duration, Source: "Zaycev.net", ArtworkURL: art, PageURL: strings.TrimRight(c.zaycev, "/") + path,
			StreamURL: ZaycevStreamURI(id)}
		if artist != "" && !domain.ArtistMatches(track, artist) || duration > 0 && duration < MinimumTrackSeconds {
			continue
		}
		tracks = append(tracks, track)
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
	_, state, err := c.zaycevPage(ctx, page)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(strings.Join(state.Props.State.Track.Info.Lyrics, "\n")), nil
}
