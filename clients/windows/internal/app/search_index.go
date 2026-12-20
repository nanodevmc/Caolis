package app

import (
	"strings"

	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/windows/internal/app/tracksearch"
)

type searchRankKey struct {
	catalog, online uint64
	query           string
}

func (m *model) currentSearchRankKey() searchRankKey {
	return searchRankKey{m.local.Revision(), m.searchResultsRevision, m.query}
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
					entries := tracksearch.Index(m.local.All())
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
			return tracksearch.MergeIndexed(nil, m.results, m.query)
		}
		m.searchIndex, m.searchRevision = tracksearch.Index(m.local.All()), revision
	}
	if m.local.Len() <= 5000 {
		return tracksearch.MergeIndexed(m.searchIndex, m.results, m.query)
	}
	key := m.currentSearchRankKey()
	if m.searchRanked != nil && m.searchRankKey == key {
		return m.searchRanked
	}
	if !m.searchRankPending && !m.closing {
		m.searchRankPending = true
		index, online := m.searchIndex, append([]domain.Track(nil), m.results...)
		go func() {
			tracks := tracksearch.MergeIndexed(index, online, key.query)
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
	return tracksearch.MergeIndexed(nil, m.results, m.query)
}
