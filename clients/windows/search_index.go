package main

import (
	"sort"
	"strings"

	"github.com/nanodevmc/caolis/internal/domain"
)

// Normalize library metadata once per catalog revision, rather than once per
// keystroke. The index is owned by the UI thread along with the model.
type searchEntry struct {
	track                     domain.Track
	artist, title, album, key string
}

type searchRankKey struct {
	catalog, online uint64
	query           string
}

func (m *model) currentSearchRankKey() searchRankKey {
	return searchRankKey{m.local.Revision(), m.searchResultsRevision, m.query}
}

func indexSearchTracks(tracks []domain.Track) []searchEntry {
	entries := make([]searchEntry, len(tracks))
	for i, t := range tracks {
		entries[i] = searchEntry{t, searchText(t.Artist), searchText(t.Title), searchText(t.Album), trackKey(t)}
	}
	return entries
}

func (m *model) searchTracks() []domain.Track {
	if strings.TrimSpace(m.query) == "" {
		return m.local.All()
	}
	revision := m.local.Revision()
	if m.searchIndex == nil || revision != m.searchRevision {
		if m.local.Len() > 1000 {
			if !m.searchIndexPending && !m.closing {
				m.searchIndexPending = true
				go func() {
					entries := indexSearchTracks(m.local.All())
					m.post(func() {
						m.searchIndexPending = false
						if m.closing {
							return
						}
						if revision == m.local.Revision() {
							m.searchIndex, m.searchRevision = entries, revision
						}
						if m.page == "search" {
							m.refreshTracks()
							m.changed()
						}
					})
				}()
			}
			return mergeIndexedSearchResults(nil, m.results, m.query)
		}
		m.searchIndex, m.searchRevision = indexSearchTracks(m.local.All()), revision
	}
	if m.local.Len() <= 5000 {
		return mergeIndexedSearchResults(m.searchIndex, m.results, m.query)
	}
	key := m.currentSearchRankKey()
	if m.searchRanked != nil && m.searchRankKey == key {
		return m.searchRanked
	}
	if !m.searchRankPending && !m.closing {
		m.searchRankPending = true
		index, online := m.searchIndex, append([]domain.Track(nil), m.results...)
		go func() {
			tracks := mergeIndexedSearchResults(index, online, key.query)
			m.post(func() {
				m.searchRankPending = false
				if m.closing {
					return
				}
				if key == m.currentSearchRankKey() {
					m.searchRankKey, m.searchRanked = key, tracks
				}
				if m.page == "search" {
					m.refreshTracks()
					m.changed()
				}
			})
		}()
	}
	// Show incoming online results while the large local ranking is computed.
	return mergeIndexedSearchResults(nil, m.results, m.query)
}

func mergeIndexedSearchResults(local []searchEntry, online []domain.Track, query string) []domain.Track {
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
	matcher := newSearchMatcher(query)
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
			add(entry.track, entry.key, matcher.score(entry.track))
		} else {
			add(entry.track, entry.key, matcher.scoreText(entry.artist, entry.title, entry.album))
		}
	}
	for _, t := range online {
		if score := matcher.score(t); score > 0 {
			add(t, trackKey(t), score)
		}
	}
	sort.SliceStable(matches, func(i, j int) bool { return matches[i].score > matches[j].score })
	result := make([]domain.Track, len(matches))
	for i, match := range matches {
		result[i] = match.track
	}
	return result
}
