package lyrics

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode"
)

const defaultBaseURL = "https://lrclib.net"

type Query struct {
	Title    string `json:"title"`
	Artist   string `json:"artist"`
	Album    string `json:"album"`
	Duration int    `json:"duration"`
}

type Record struct {
	PlainLyrics  string `json:"plainLyrics,omitempty"`
	SyncedLyrics string `json:"syncedLyrics,omitempty"`
	TrackName    string `json:"trackName,omitempty"`
	ArtistName   string `json:"artistName,omitempty"`
}

type Provider struct {
	baseURL string
	client  *http.Client
}

func NewProvider() *Provider {
	return &Provider{baseURL: defaultBaseURL, client: &http.Client{Timeout: 9 * time.Second}}
}

func (p *Provider) Lookup(ctx context.Context, query Query) (*Record, error) {
	if strings.TrimSpace(query.Title) == "" || strings.TrimSpace(query.Artist) == "" {
		return nil, nil
	}
	values := url.Values{"track_name": {query.Title}, "artist_name": {query.Artist}}
	if strings.TrimSpace(query.Album) != "" {
		values.Set("album_name", query.Album)
	}
	if query.Duration > 0 {
		values.Set("duration", fmt.Sprint(query.Duration))
	}
	var exact Record
	err := p.getJSON(ctx, "/api/get?"+values.Encode(), &exact)
	if err == nil {
		if exact.PlainLyrics != "" || exact.SyncedLyrics != "" {
			return &exact, nil
		}
	} else if !errors.Is(err, errNotFound) {
		return nil, err
	}

	var candidates []Record
	search := url.Values{"q": {query.Artist + " " + query.Title}}
	if err := p.getJSON(ctx, "/api/search?"+search.Encode(), &candidates); err != nil {
		return nil, err
	}
	title, artist := normalize(query.Title), normalize(query.Artist)
	for i := range candidates {
		candidateTitle, candidateArtist := normalize(candidates[i].TrackName), normalize(candidates[i].ArtistName)
		if !matches(candidateTitle, title) || (artist != "" && !matches(candidateArtist, artist)) {
			continue
		}
		if candidates[i].PlainLyrics != "" || candidates[i].SyncedLyrics != "" {
			return &candidates[i], nil
		}
	}
	return nil, nil
}

var errNotFound = errors.New("lyrics not found")

func (p *Provider) getJSON(ctx context.Context, path string, target any) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(p.baseURL, "/")+path, nil)
	if err != nil {
		return err
	}
	request.Header.Set("Accept", "application/json")
	request.Header.Set("User-Agent", "Caolis/0.1 (+https://github.com/nanodevmc/Caolis; lyrics lookup)")
	response, err := p.client.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusNotFound {
		return errNotFound
	}
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("LRCLIB returned HTTP %d", response.StatusCode)
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 2<<20)).Decode(target); err != nil {
		return fmt.Errorf("decode LRCLIB response: %w", err)
	}
	return nil
}

func matches(candidate, requested string) bool {
	return candidate == requested || (candidate != "" && (strings.Contains(candidate, requested) || strings.Contains(requested, candidate)))
}

func normalize(value string) string {
	var builder strings.Builder
	for _, r := range strings.ToLower(value) {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			builder.WriteRune(r)
		}
	}
	return builder.String()
}
