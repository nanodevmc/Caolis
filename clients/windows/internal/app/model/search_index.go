package model

import (
	"strings"

	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/windows/internal/app/tracksearch"
)

type searchRankKey struct {
	catalog, online uint64
	query           string
}

func (m *Model) currentSearchRankKey() searchRankKey {
	return searchRankKey{m.Local.Revision(), m.searchResultsRevision, m.Query}
}

func (m *Model) searchTracks() []domain.Track {
	if strings.TrimSpace(m.Query) == "" {
		return m.Local.All()
	}
	revision := m.Local.Revision()
	if m.searchIndex == nil || revision != m.searchRevision {
		if m.Local.Len() > 1000 {
			if !m.SearchIndexPending && !m.Closing {
				m.SearchIndexPending = true
				go func() {
					entries := tracksearch.Index(m.Local.All())
					m.Post(func() {
						m.SearchIndexPending = false
						if m.Closing {
							return
						}
						if revision == m.Local.Revision() {
							m.searchIndex, m.searchRevision = entries, revision
						}
						if m.Page == "search" {
							m.RefreshTracks()
							m.Changed()
						}
					})
				}()
			}
			return tracksearch.MergeIndexed(nil, m.Results, m.Query)
		}
		m.searchIndex, m.searchRevision = tracksearch.Index(m.Local.All()), revision
	}
	if m.Local.Len() <= 5000 {
		return tracksearch.MergeIndexed(m.searchIndex, m.Results, m.Query)
	}
	key := m.currentSearchRankKey()
	if m.searchRanked != nil && m.searchRankKey == key {
		return m.searchRanked
	}
	if !m.SearchRankPending && !m.Closing {
		m.SearchRankPending = true
		index, online := m.searchIndex, append([]domain.Track(nil), m.Results...)
		go func() {
			tracks := tracksearch.MergeIndexed(index, online, key.query)
			m.Post(func() {
				m.SearchRankPending = false
				if m.Closing {
					return
				}
				if key == m.currentSearchRankKey() {
					m.searchRankKey, m.searchRanked = key, tracks
				}
				if m.Page == "search" {
					m.RefreshTracks()
					m.Changed()
				}
			})
		}()
	}
	// Show incoming online results while the large local ranking is computed.
	return tracksearch.MergeIndexed(nil, m.Results, m.Query)
}
