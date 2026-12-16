package online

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

	"github.com/nanodevmc/caolis/internal/domain"
)

// Zaycev exposes metadata and lyrics in the public pages' Next.js state.
// Playback is left to the source site when no public stream URL is provided.
var nextData = regexp.MustCompile(`(?s)<script[^>]*id="__NEXT_DATA__"[^>]*>(.*?)</script>`)
var zaycevTrackPath = regexp.MustCompile(`/pages/[0-9]+/([0-9]+)\.shtml`)

type zaycevTrack struct {
	Title    string `json:"track"`
	Artist   string `json:"artistName"`
	Duration string `json:"duration"`
	Artwork  string `json:"imageJpg"`
}

type zaycevState struct {
	Props struct {
		State struct {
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
		return nil, state, fmt.Errorf("Zaycev returned HTTP %d", resp.StatusCode)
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
	address := endpointWithQuery(strings.TrimRight(c.zaycev, "/")+"/search.html", url.Values{"query_search": {query}})
	body, state, err := c.zaycevPage(ctx, address)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	tracks := make([]domain.Track, 0, len(state.Props.State.Playlist.Info))
	for _, path := range zaycevTrackPath.FindAllString(string(body), -1) {
		id := zaycevTrackPath.FindStringSubmatch(path)[1]
		item, ok := state.Props.State.Playlist.Info[id]
		if !ok || seen[id] || strings.TrimSpace(item.Title) == "" {
			continue
		}
		seen[id] = true
		duration := 0
		parts := strings.Split(item.Duration, ":")
		if len(parts) == 2 {
			minutes, _ := strconv.Atoi(parts[0])
			seconds, _ := strconv.Atoi(parts[1])
			duration = minutes*60 + seconds
		}
		art := item.Artwork
		if u, err := url.Parse(art); err != nil || u.Scheme != "https" {
			art = ""
		}
		tracks = append(tracks, domain.Track{ID: "zaycev-" + id, Title: item.Title, Artist: item.Artist,
			DurationSeconds: duration, Source: "Zaycev.net", ArtworkURL: art, PageURL: strings.TrimRight(c.zaycev, "/") + path})
		if len(tracks) >= 50 {
			break
		}
	}
	return tracks, nil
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
