package tracksearch

import (
	"sort"
	"strings"
	"unicode"

	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/internal/searchquery"
)

// Normalize library metadata once per catalog revision, rather than once per
// keystroke. The index is owned by the UI thread along with the model.
type Entry struct {
	track                     domain.Track
	artist, title, album, key string
}

func Index(tracks []domain.Track) []Entry {
	entries := make([]Entry, len(tracks))
	for i, t := range tracks {
		entries[i] = Entry{t, text(t.Artist), text(t.Title), text(t.Album), TrackKey(t)}
	}
	return entries
}

func Normalize(s string) string { return strings.ToLower(strings.Join(strings.Fields(s), " ")) }

func text(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, s)
}

type Matcher struct {
	query   string
	fields  []string
	filters searchquery.Query
}

func NewMatcher(query string) Matcher {
	filters := searchquery.Parse(query)
	m := Matcher{query: text(filters.Text), filters: filters}
	fields := strings.Fields(filters.Text)
	if len(fields) > 1 {
		for _, field := range fields {
			if token := text(field); token != "" {
				m.fields = append(m.fields, token)
			}
		}
	}
	return m
}

func (m Matcher) Score(t domain.Track) int {
	if !m.filters.MatchesFields(t) {
		return 0
	}
	if m.query == "" && (m.filters.HasAuthor || m.filters.HasSong) {
		return 100
	}
	return m.scoreText(text(t.Artist), text(t.Title), text(t.Album))
}

func (m Matcher) scoreText(artist, title, album string) int {
	q := m.query
	if q == "" {
		return 0
	}
	switch {
	case artist == q || title == q:
		return 100
	case strings.HasPrefix(artist, q):
		return 85
	case strings.HasPrefix(title, q):
		return 80
	case strings.Contains(artist, q):
		return 70
	case strings.Contains(title, q):
		return 60
	case strings.Contains(album, q):
		return 40
	}
	if len(m.fields) > 0 {
		all := artist + title + album
		for _, token := range m.fields {
			if !strings.Contains(all, token) {
				return 0
			}
		}
		return 50
	}
	return 0
}

func Relevance(t domain.Track, query string) int {
	return NewMatcher(query).Score(t)
}

func Matches(t domain.Track, q string) bool {
	return strings.TrimSpace(q) == "" || Relevance(t, q) > 0
}

// Merge local and online matches before sorting, keeping the playable copy of
// duplicate recordings. Local matches retain priority when quality is equal.
func Merge(local, online []domain.Track, query string) []domain.Track {
	if strings.TrimSpace(query) == "" {
		return local
	}
	return MergeIndexed(Index(local), online, query)
}

func TrackKey(t domain.Track) string { return Normalize(t.Title) + "|" + Normalize(t.Artist) }

// Prefer a playable result over a page-only result for the same recording.
func MergeArtists(existing, incoming []domain.Track, name string) []domain.Track {
	index := make(map[string]int, len(existing)+len(incoming))
	for i, t := range existing {
		index[TrackKey(t)] = i
	}
	quality := func(t domain.Track) int {
		score := 0
		if t.Path != "" {
			score += 4
		} else if t.StreamURL != "" {
			score += 2
		}
		if t.ArtworkURL != "" || len(t.Artwork) > 0 || t.ArtworkPath != "" {
			score++
		}
		return score
	}
	for _, t := range incoming {
		if !domain.ArtistMatches(t, name) {
			continue
		}
		key := TrackKey(t)
		if i, ok := index[key]; ok {
			if quality(t) > quality(existing[i]) {
				existing[i] = t
			}
			continue
		}
		index[key] = len(existing)
		existing = append(existing, t)
	}
	return existing
}

func MergeIndexed(local []Entry, online []domain.Track, query string) []domain.Track {
	type match struct {
		track domain.Track
		score int
	}
	quality := func(t domain.Track) int {
		if t.Path != "" {
			return 2
		}
		if t.StreamURL != "" {
			return 1
		}
		return 0
	}
	var matches []match
	index := make(map[string]int)
	matcher := NewMatcher(query)
	add := func(t domain.Track, key string, score int) {
		if score == 0 {
			return
		}
		if key == "|" {
			key = t.ID
		}
		if i, ok := index[key]; ok {
			if quality(t) > quality(matches[i].track) {
				matches[i] = match{t, score}
			}
			return
		}
		index[key] = len(matches)
		matches = append(matches, match{t, score})
	}
	for _, entry := range local {
		if matcher.filters.HasAuthor || matcher.filters.HasSong {
			add(entry.track, entry.key, matcher.Score(entry.track))
		} else {
			add(entry.track, entry.key, matcher.scoreText(entry.artist, entry.title, entry.album))
		}
	}
	for _, t := range online {
		if score := matcher.Score(t); score > 0 {
			add(t, TrackKey(t), score)
		}
	}
	sort.SliceStable(matches, func(i, j int) bool { return matches[i].score > matches[j].score })
	result := make([]domain.Track, len(matches))
	for i, match := range matches {
		result[i] = match.track
	}
	return result
}
