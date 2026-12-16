package lyrics

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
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
	PlainLyrics  string  `json:"plainLyrics,omitempty"`
	SyncedLyrics string  `json:"syncedLyrics,omitempty"`
	TrackName    string  `json:"trackName,omitempty"`
	ArtistName   string  `json:"artistName,omitempty"`
	AlbumName    string  `json:"albumName,omitempty"`
	Duration     float64 `json:"duration,omitempty"`
	Source       string  `json:"source,omitempty"`
}

type Provider struct {
	baseURL     string
	fallbackURL string
	client      *http.Client
}

func NewProvider() *Provider {
	return &Provider{baseURL: defaultBaseURL, fallbackURL: "https://api.lyrics.ovh/v1", client: &http.Client{Timeout: 7 * time.Second}}
}

func (p *Provider) Lookup(ctx context.Context, query Query) (*Record, error) {
	record, err := p.lookupLRCLIB(ctx, query)
	if record != nil {
		record.Source = "LRCLIB"
		return record, nil
	}
	if p.fallbackURL != "" && strings.TrimSpace(query.Title) != "" && strings.TrimSpace(query.Artist) != "" && ctx.Err() == nil {
		fallback, fallbackErr := p.lookupPlain(ctx, query)
		if fallback != nil {
			return fallback, nil
		}
		if err == nil && fallbackErr != nil {
			return nil, fallbackErr
		}
	}
	return nil, err
}

func (p *Provider) lookupLRCLIB(ctx context.Context, query Query) (*Record, error) {
	query.Title = strings.TrimSpace(query.Title)
	query.Artist = strings.TrimSpace(query.Artist)
	if query.Title == "" {
		return nil, nil
	}
	if query.Artist != "" {
		values := url.Values{"track_name": {query.Title}, "artist_name": {query.Artist}}
		if strings.TrimSpace(query.Album) != "" {
			values.Set("album_name", query.Album)
		}
		if query.Duration > 0 {
			values.Set("duration", fmt.Sprint(query.Duration))
		}
		var exact Record
		err := p.getJSON(ctx, "/api/get?"+values.Encode(), &exact)
		if err == nil && hasLyrics(exact) {
			return &exact, nil
		}
		if err != nil && !errors.Is(err, errNotFound) {
			return nil, err
		}
	}

	// Try structured fields first, then a title-only search to recover from
	// featured-artist tags and inconsistent punctuation in local metadata.
	searches := []url.Values{}
	if query.Artist != "" {
		searches = append(searches, url.Values{"track_name": {query.Title}, "artist_name": {query.Artist}})
	}
	searches = append(searches, url.Values{"q": {query.Title}})
	var best *Record
	bestScore := 0
	for _, search := range searches {
		var candidates []Record
		if err := p.getJSON(ctx, "/api/search?"+search.Encode(), &candidates); err != nil {
			if best != nil {
				return best, nil
			}
			return nil, err
		}
		for i := range candidates {
			score := matchScore(query, candidates[i])
			if hasLyrics(candidates[i]) && score > bestScore {
				copy := candidates[i]
				best, bestScore = &copy, score
			}
		}
		if bestScore >= 90 {
			return best, nil
		}
	}
	return best, nil
}

func (p *Provider) lookupPlain(ctx context.Context, query Query) (*Record, error) {
	endpoint := strings.TrimRight(p.fallbackURL, "/") + "/" + url.PathEscape(strings.TrimSpace(query.Artist)) + "/" + url.PathEscape(strings.TrimSpace(query.Title))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Caolis/0.1 (https://github.com/nanodevmc/Caolis)")
	resp, err := p.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return nil, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Lyrics.ovh returned HTTP %d", resp.StatusCode)
	}
	var result struct {
		Lyrics string `json:"lyrics"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&result); err != nil {
		return nil, err
	}
	if strings.TrimSpace(result.Lyrics) == "" {
		return nil, nil
	}
	return &Record{TrackName: query.Title, ArtistName: query.Artist, PlainLyrics: result.Lyrics, Source: "Lyrics.ovh"}, nil
}

func hasLyrics(r Record) bool {
	return strings.TrimSpace(r.PlainLyrics) != "" || strings.TrimSpace(r.SyncedLyrics) != ""
}

var versionSuffix = regexp.MustCompile(`(?i)\s*[\[(](?:official (?:audio|video)|lyrics?|remaster(?:ed)?(?: \d{4})?|live|radio edit|explicit|clean)[\])]$`)
var artistSeparator = regexp.MustCompile(`(?i)\s+(?:feat\.?|ft\.?|featuring|x|×|&|and)\s+|[;,]`)

func baseTitle(s string) string {
	for {
		next := versionSuffix.ReplaceAllString(strings.TrimSpace(s), "")
		if next == strings.TrimSpace(s) {
			return normalize(next)
		}
		s = next
	}
}

func matchScore(q Query, r Record) int {
	title, candidate := baseTitle(q.Title), baseTitle(r.TrackName)
	if title == "" || title != candidate {
		return 0
	}
	score := 50
	if normalize(q.Title) == normalize(r.TrackName) {
		score += 15
	}
	if q.Artist != "" {
		requested, actual := normalize(q.Artist), normalize(r.ArtistName)
		if requested == actual {
			score += 35
		} else {
			a, b := artistSeparator.Split(q.Artist, -1), artistSeparator.Split(r.ArtistName, -1)
			matched := false
			for _, x := range a {
				for _, y := range b {
					if len([]rune(normalize(x))) >= 3 && normalize(x) == normalize(y) {
						matched = true
					}
				}
			}
			if !matched {
				return 0
			}
			score += 20
		}
	}
	if q.Album != "" && normalize(q.Album) == normalize(r.AlbumName) {
		score += 5
	}
	if q.Duration > 0 && r.Duration > 0 && mathAbs(float64(q.Duration)-r.Duration) <= 3 {
		score += 5
	}
	if r.SyncedLyrics != "" {
		score++
	}
	// An artist-less query needs additional evidence to avoid unrelated songs.
	if q.Artist == "" && score < 70 {
		return 0
	}
	return score
}

func mathAbs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

var errNotFound = errors.New("lyrics not found")

func (p *Provider) getJSON(ctx context.Context, path string, target any) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(p.baseURL, "/")+path, nil)
	if err != nil {
		return err
	}
	request.Header.Set("Accept", "application/json")
	request.Header.Set("User-Agent", "Caolis/0.1 (+https://github.com/nanodevmc/Caolis; lyrics lookup)")
	request.Header.Set("Lrclib-Client", "Caolis/0.1 (https://github.com/nanodevmc/Caolis)")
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
