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
	"sort"
	"strings"
	"time"
	"unicode"

	caolis "github.com/nanodevmc/caolis"
	"github.com/nanodevmc/caolis/core/domain"
	"github.com/nanodevmc/caolis/core/netcache"
	"github.com/nanodevmc/caolis/core/online"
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
	neteaseURL  string
	qqURL       string
	client      *http.Client
	zaycev      *online.Catalog
}

func NewProvider() *Provider {
	return &Provider{baseURL: defaultBaseURL, fallbackURL: "https://api.lyrics.ovh/v1",
		neteaseURL: "https://music.163.com", qqURL: "https://c.y.qq.com",
		client: netcache.NewClient(7 * time.Second), zaycev: online.NewCatalog()}
}

func GeniusSearchURL(query Query) string {
	query = cleanQuery(query)
	title := domain.TrackSearchTitle(query.Title)
	terms := strings.TrimSpace(strings.Join([]string{query.Artist, title}, " "))
	if terms == "" {
		return ""
	}
	return "https://genius.com/search?" + url.Values{"q": {terms}}.Encode()
}

func (p *Provider) Lookup(ctx context.Context, query Query) (*Record, error) {
	query = cleanQuery(query)
	query.Title = domain.TrackSearchTitle(query.Title)
	if strings.TrimSpace(query.Title) == "" {
		return nil, nil
	}
	// Sources run independently. A quick fallback should not wait for a slow
	// regional request, while synchronized LRCLIB results get a short head start.
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	type result struct {
		record *Record
		err    error
		rank   int
	}
	results := make(chan result, 5)
	remaining := 0
	launch := func(rank int, lookup func(context.Context, Query) (*Record, error)) {
		remaining++
		go func() {
			record, err := lookup(ctx, query)
			results <- result{record: record, err: err, rank: rank}
		}()
	}
	launch(0, func(ctx context.Context, q Query) (*Record, error) {
		record, err := p.lookupLRCLIB(ctx, q)
		if record != nil {
			record.Source = "LRCLIB"
		}
		return record, err
	})
	if p.zaycev != nil && strings.TrimSpace(query.Artist) != "" {
		launch(1, p.lookupZaycev)
	}
	if p.fallbackURL != "" && strings.TrimSpace(query.Artist) != "" {
		launch(2, p.lookupPlain)
	}
	if p.neteaseURL != "" && query.Artist != "" {
		launch(3, p.lookupNetease)
	}
	if p.qqURL != "" && query.Artist != "" {
		launch(4, p.lookupQQ)
	}
	var best *Record
	bestRank := 3
	var lastErr error
	var grace *time.Timer
	var graceC <-chan time.Time
	defer func() {
		if grace != nil {
			grace.Stop()
		}
	}()
	for remaining > 0 {
		select {
		case found := <-results:
			remaining--
			if found.record != nil && (best == nil || lyricQuality(*found.record) > lyricQuality(*best) ||
				lyricQuality(*found.record) == lyricQuality(*best) && found.rank < bestRank) {
				best, bestRank = found.record, found.rank
				if bestRank == 0 && lyricLines(*best) >= 4 {
					return best, nil
				}
				if grace == nil {
					wait := 800 * time.Millisecond
					if lyricLines(*best) < 4 {
						wait = 3 * time.Second
					}
					grace = time.NewTimer(wait)
					graceC = grace.C
				}
			}
			if found.err != nil {
				lastErr = found.err
			}
		case <-graceC:
			return best, nil
		case <-ctx.Done():
			if best != nil {
				return best, nil
			}
			return nil, ctx.Err()
		}
	}
	if best != nil {
		return best, nil
	}
	return nil, lastErr
}

// Short snippets must not prevent another provider from returning the full text.
func lyricLines(r Record) int {
	text := r.SyncedLyrics
	if strings.TrimSpace(text) == "" {
		text = r.PlainLyrics
	}
	n := 0
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(lrcTimestamp.ReplaceAllString(line, ""))
		if line != "" {
			n++
		}
	}
	return n
}

var lrcTimestamp = regexp.MustCompile(`\[[0-9]{1,3}:[0-9]{2}(?:\.[0-9]+)?\]`)

func lyricQuality(r Record) int {
	lines := lyricLines(r)
	if lines < 4 {
		return lines
	}
	if r.SyncedLyrics != "" {
		return 100
	}
	return 50
}

// Local file tags sometimes repeat the artist in the title or contain a filename.
func cleanQuery(q Query) Query {
	q.Title, q.Artist, q.Album = strings.TrimSpace(q.Title), strings.TrimSpace(q.Artist), strings.TrimSpace(q.Album)
	for _, ext := range []string{".mp3", ".m4a", ".flac", ".ogg", ".wav", ".opus"} {
		if strings.HasSuffix(strings.ToLower(q.Title), ext) {
			q.Title = strings.TrimSpace(q.Title[:len(q.Title)-len(ext)])
			break
		}
	}
	if q.Artist == "" {
		for _, sep := range []string{" - ", " – ", " — "} {
			if parts := strings.SplitN(q.Title, sep, 2); len(parts) == 2 && strings.TrimSpace(parts[0]) != "" && strings.TrimSpace(parts[1]) != "" {
				q.Artist, q.Title = strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
				break
			}
		}
	} else {
		for _, artist := range append([]string{q.Artist}, artistSeparator.Split(q.Artist, -1)...) {
			artist = strings.TrimSpace(artist)
			if len([]rune(artist)) < 3 {
				continue
			}
			for _, sep := range []string{" - ", " – ", " — ", " "} {
				prefix, suffix := artist+sep, sep+artist
				if len(q.Title) > len(prefix) && strings.EqualFold(q.Title[:len(prefix)], prefix) {
					q.Title = strings.TrimSpace(q.Title[len(prefix):])
					return q
				}
				if len(q.Title) > len(suffix) && strings.EqualFold(q.Title[len(q.Title)-len(suffix):], suffix) {
					q.Title = strings.TrimSpace(q.Title[:len(q.Title)-len(suffix)])
					return q
				}
			}
		}
	}
	return q
}

func (p *Provider) lookupZaycev(ctx context.Context, query Query) (*Record, error) {
	tracks, err := p.zaycev.SearchSource(ctx, query.Title, "zaycev")
	if err != nil {
		return nil, err
	}
	type candidate struct{ index, score int }
	var matches []candidate
	for i, track := range tracks {
		score := matchScore(query, Record{TrackName: track.Title, ArtistName: track.Artist, Duration: float64(track.DurationSeconds)})
		if score >= 80 {
			matches = append(matches, candidate{i, score})
		}
	}
	sort.SliceStable(matches, func(i, j int) bool { return matches[i].score > matches[j].score })
	for i, match := range matches {
		if i >= 3 {
			break
		}
		track := tracks[match.index]
		text, err := p.zaycev.ZaycevLyrics(ctx, track.PageURL)
		if err == nil && text != "" {
			return &Record{TrackName: track.Title, ArtistName: track.Artist, PlainLyrics: text, Source: "Zaycev.net"}, nil
		}
	}
	return nil, nil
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
		// Exact lookup can fail independently of search. Try the search endpoints too.
	}

	// Try structured fields first, then a title-only search to recover from
	// featured-artist tags and inconsistent punctuation in local metadata.
	searches := []url.Values{}
	// Russian catalogues frequently spell ё as е. Search both spellings while
	// comparing candidates with the same normalization used for local tags.
	titles := []string{foldRussianYo(query.Title)}
	if titles[0] != query.Title {
		titles = append(titles, query.Title)
	}
	for _, title := range titles {
		if query.Artist != "" {
			searches = append(searches, url.Values{"track_name": {title}, "artist_name": {query.Artist}})
		}
		searches = append(searches, url.Values{"q": {title}})
	}
	var best *Record
	bestScore := 0
	var lastErr error
	for _, search := range searches {
		var candidates []Record
		if err := p.getJSON(ctx, "/api/search?"+search.Encode(), &candidates); err != nil {
			if best != nil {
				return best, nil
			}
			lastErr = err
			continue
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
	if best != nil {
		return best, nil
	}
	return nil, lastErr
}

func (p *Provider) lookupPlain(ctx context.Context, query Query) (*Record, error) {
	endpoint := strings.TrimRight(p.fallbackURL, "/") + "/" + url.PathEscape(strings.TrimSpace(query.Artist)) + "/" + url.PathEscape(strings.TrimSpace(query.Title))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", caolis.UserAgent())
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

var artistSeparator = regexp.MustCompile(`(?i)\s+(?:feat\.?|ft\.?|featuring|x|×|&|and)\s+|[;,]`)

func baseTitle(s string) string {
	return normalize(domain.TrackSearchTitle(s))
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
	request.Header.Set("User-Agent", caolis.UserAgent())
	request.Header.Set("Lrclib-Client", caolis.UserAgent())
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
	for _, r := range strings.ToLower(foldRussianYo(value)) {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			builder.WriteRune(r)
		}
	}
	return builder.String()
}

func foldRussianYo(value string) string {
	return strings.NewReplacer("ё", "е", "Ё", "Е").Replace(value)
}
