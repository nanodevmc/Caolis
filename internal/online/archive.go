package online

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/internal/netcache"
)

const defaultBaseURL = "https://archive.org"

type Provider struct {
	baseURL string
	client  *http.Client
}

func NewProvider() *Provider {
	return &Provider{baseURL: defaultBaseURL, client: netcache.NewClient(12 * time.Second)}
}

type searchResponse struct {
	Response struct {
		Docs []searchItem `json:"docs"`
	} `json:"response"`
}

type searchItem struct {
	Identifier string `json:"identifier"`
	Title      string `json:"title"`
	Creator    any    `json:"creator"`
	License    string `json:"licenseurl"`
	Language   string `json:"language"`
	Subject    any    `json:"subject"`
}

type metadataResponse struct {
	Metadata struct {
		Title       string `json:"title"`
		Creator     any    `json:"creator"`
		Album       string `json:"album"`
		Subject     any    `json:"subject"`
		License     string `json:"licenseurl"`
		Language    string `json:"language"`
		Date        string `json:"date"`
		Year        string `json:"year"`
		Description string `json:"description"`
	} `json:"metadata"`
	Files []archiveFile `json:"files"`
}

type archiveFile struct {
	Name    string `json:"name"`
	Format  string `json:"format"`
	Size    string `json:"size"`
	Length  any    `json:"length"`
	Private any    `json:"private"`
	Source  string `json:"source"`
}

func (p *Provider) Search(ctx context.Context, text string) ([]domain.Track, error) {
	terms := queryTerms(text)
	if len(terms) == 0 {
		return []domain.Track{}, nil
	}
	query := buildArchiveQuery(terms)
	endpoint, err := url.Parse(p.baseURL + "/advancedsearch.php")
	if err != nil {
		return nil, err
	}
	values := endpoint.Query()
	values.Set("q", query)
	values.Set("fl[]", "identifier,title,creator,licenseurl,language,subject")
	values.Set("rows", "100")
	values.Set("page", "1")
	values.Set("sort[]", "downloads desc")
	values.Set("output", "json")
	endpoint.RawQuery = values.Encode()

	var found searchResponse
	if err := p.getJSON(ctx, endpoint.String(), &found); err != nil {
		return nil, err
	}
	items := found.Response.Docs
	if len(items) > 32 {
		items = items[:32]
	}
	resolved := make([]domain.Track, len(items))
	valid := make([]bool, len(items))
	var mu sync.Mutex
	var wg sync.WaitGroup
	semaphore := make(chan struct{}, 8)
searchItems:
	for i, item := range items {
		item := item
		if item.Identifier == "" {
			continue
		}
		select {
		case semaphore <- struct{}{}:
		case <-ctx.Done():
			break searchItems
		}
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			defer func() { <-semaphore }()
			track, ok := p.loadTrack(ctx, item)
			if ok {
				mu.Lock()
				resolved[index] = track
				valid[index] = true
				mu.Unlock()
			}
		}(i)
	}
	wg.Wait()
	type rankedTrack struct {
		track domain.Track
		score int
	}
	tracks := make([]rankedTrack, 0, len(items))
	for i, ok := range valid {
		if ok {
			score := trackRelevance(resolved[i], terms)
			if score > 0 {
				tracks = append(tracks, rankedTrack{track: resolved[i], score: score})
			}
		}
	}
	sort.SliceStable(tracks, func(i, j int) bool { return tracks[i].score > tracks[j].score })
	result := make([]domain.Track, len(tracks))
	for i := range tracks {
		result[i] = tracks[i].track
	}
	if len(result) == 0 && ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return result, nil
}

func BuildQuery(text string) string {
	terms := queryTerms(text)
	if len(terms) == 0 {
		return ""
	}
	return buildArchiveQuery(terms)
}

func buildArchiveQuery(terms []string) string {
	clauses := make([]string, 0, len(terms)*4)
	for _, term := range terms {
		quoted := strings.TrimPrefix(strings.TrimSuffix(term, `"`), `text:"`)
		clauses = append(clauses, `title:"`+quoted+`"`, `creator:"`+quoted+`"`, `subject:"`+quoted+`"`, `text:"`+quoted+`"`)
	}
	return "mediatype:audio AND format:MP3 AND licenseurl:*creativecommons.org* AND (" + strings.Join(clauses, " OR ") + ")"
}

func trackRelevance(track domain.Track, terms []string) int {
	title := strings.ToLower(track.Title)
	creator := strings.ToLower(track.Artist)
	genre := strings.ToLower(track.Genre)
	score := 0
	for _, term := range terms {
		needle := strings.ToLower(strings.TrimPrefix(strings.TrimSuffix(term, `"`), `text:"`))
		switch {
		case title == needle:
			score += 8
		case strings.Contains(title, needle):
			score += 6
		case creator == needle:
			score += 7
		case strings.Contains(creator, needle):
			score += 5
		case strings.Contains(genre, needle):
			score += 2
		}
	}
	return score
}

func (p *Provider) loadTrack(ctx context.Context, item searchItem) (domain.Track, bool) {
	endpoint := p.baseURL + "/metadata/" + url.PathEscape(item.Identifier)
	var metadata metadataResponse
	if err := p.getJSON(ctx, endpoint, &metadata); err != nil {
		return domain.Track{}, false
	}
	license := firstNonEmpty(metadata.Metadata.License, item.License)
	if !creativeCommons(license) {
		return domain.Track{}, false
	}
	filename, duration := chooseAudioFile(metadata.Files)
	if filename == "" {
		return domain.Track{}, false
	}
	title := firstNonEmpty(metadata.Metadata.Title, item.Title)
	if title == "" {
		title = item.Identifier
	}
	creator := firstNonEmpty(displayValue(metadata.Metadata.Creator), displayValue(item.Creator))
	artists := creatorNames(metadata.Metadata.Creator)
	if len(artists) == 0 {
		artists = creatorNames(item.Creator)
	}
	if creator == "" {
		creator = "Internet Archive"
	}
	lang := firstNonEmpty(metadata.Metadata.Language, item.Language)
	key := sha256.Sum256([]byte(item.Identifier + "/" + filename))
	id := "ia-" + hex.EncodeToString(key[:12])
	base := strings.TrimRight(p.baseURL, "/")
	return domain.Track{
		ID:              id,
		Title:           title,
		Artist:          creator,
		Artists:         artists,
		Album:           firstNonEmpty(metadata.Metadata.Album, item.Title, metadata.Metadata.Year, metadata.Metadata.Date),
		Genre:           firstNonEmpty(displayValue(metadata.Metadata.Subject), displayValue(item.Subject)),
		Language:        lang,
		DurationSeconds: duration,
		Source:          "Internet Archive",
		ArtworkURL:      base + "/services/img/" + url.PathEscape(item.Identifier),
		StreamURL:       base + "/download/" + url.PathEscape(item.Identifier) + "/" + url.PathEscape(filename),
		PageURL:         base + "/details/" + url.PathEscape(item.Identifier),
		LicenseURL:      license,
		AddedAt:         time.Now(),
	}, true
}

func creatorNames(value any) []string {
	values, ok := value.([]any)
	if !ok {
		return nil
	}
	names := make([]string, 0, len(values))
	for _, entry := range values {
		if name, ok := entry.(string); ok && strings.TrimSpace(name) != "" {
			names = append(names, strings.TrimSpace(name))
		}
	}
	return names
}

func (p *Provider) getJSON(ctx context.Context, endpoint string, target any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "Caolis/0.1 (+https://github.com/nanodevmc/Caolis; open audio search)")
	resp, err := p.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Internet Archive returned HTTP %d", resp.StatusCode)
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(target); err != nil {
		return fmt.Errorf("decode Internet Archive response: %w", err)
	}
	return nil
}

func queryTerms(text string) []string {
	text = strings.TrimSpace(text)
	if len([]rune(text)) > 120 {
		text = string([]rune(text)[:120])
	}
	var terms []string
	var b strings.Builder
	flush := func() {
		if b.Len() > 0 {
			terms = append(terms, "text:"+strconv.Quote(b.String()))
			b.Reset()
		}
	}
	for _, r := range text {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			b.WriteRune(r)
		} else {
			flush()
		}
	}
	flush()
	if len(terms) > 8 {
		terms = terms[:8]
	}
	return terms
}

func chooseAudioFile(files []archiveFile) (string, int) {
	bestName, bestLength := "", 0
	bestScore := -1
	for _, file := range files {
		name := strings.TrimSpace(file.Name)
		lower := strings.ToLower(name)
		if name == "" || isPrivate(file.Private) || !strings.HasSuffix(lower, ".mp3") {
			continue
		}
		score := 1
		format := strings.ToLower(file.Format)
		if strings.Contains(format, "128kbps") || strings.Contains(format, "vbr mp3") {
			score = 3
		} else if strings.Contains(format, "64kbps") {
			score = 2
		}
		length := numberValue(file.Length)
		if score > bestScore || (score == bestScore && int(length) > bestLength) {
			bestName, bestScore, bestLength = name, score, int(length)
		}
	}
	return bestName, bestLength
}

func numberValue(value any) float64 {
	switch v := value.(type) {
	case float64:
		return v
	case string:
		parsed, _ := strconv.ParseFloat(v, 64)
		return parsed
	default:
		return 0
	}
}

func isPrivate(value any) bool {
	switch v := value.(type) {
	case bool:
		return v
	case string:
		return strings.EqualFold(strings.TrimSpace(v), "true")
	default:
		return false
	}
}

func creativeCommons(license string) bool {
	license = strings.ToLower(strings.TrimSpace(license))
	return strings.HasPrefix(license, "https://creativecommons.org/") || strings.HasPrefix(license, "http://creativecommons.org/")
}

func displayValue(value any) string {
	switch v := value.(type) {
	case string:
		return strings.TrimSpace(v)
	case []any:
		parts := make([]string, 0, len(v))
		for _, item := range v {
			if text, ok := item.(string); ok && strings.TrimSpace(text) != "" {
				parts = append(parts, strings.TrimSpace(text))
			}
		}
		return strings.Join(parts, ", ")
	default:
		return ""
	}
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value = strings.TrimSpace(value); value != "" {
			return value
		}
	}
	return ""
}
