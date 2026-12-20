package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/nanodevmc/caolis/internal/audiofeatures"
	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/internal/library"
	"github.com/nanodevmc/caolis/internal/listening"
	"github.com/nanodevmc/caolis/internal/lyrics"
	"github.com/nanodevmc/caolis/internal/online"
	"github.com/nanodevmc/caolis/internal/player"
	"github.com/nanodevmc/caolis/internal/preferences"
	"github.com/nanodevmc/caolis/internal/profile"
	"github.com/nanodevmc/caolis/internal/recommend"
	"github.com/nanodevmc/caolis/internal/searchquery"
	"github.com/nanodevmc/caolis/windows/internal/app/batch"
	"github.com/nanodevmc/caolis/windows/internal/app/storage"
)

type lyricLookup interface {
	Lookup(context.Context, lyrics.Query) (*lyrics.Record, error)
}

// Audio analysis is useful in the background and must not compete with playback.
var audioAnalysisSlot = make(chan struct{}, 1)

// model is mutated only on the UI thread. Workers return through post.
type model struct {
	root                                                string
	settings                                            *preferences.Store
	stats                                               *listening.Store
	statsWriter, settingsWriter                         *storage.SerialWriter
	closing                                             bool
	local                                               *library.Catalog
	remote                                              *online.Catalog
	lyricProvider                                       lyricLookup
	queue                                               *player.Queue
	prefetch                                            *trackPrefetch
	sessions                                            *player.SessionStore
	sessionWriter                                       *storage.SessionWriter
	audio                                               *audioOutput
	post                                                func(func())
	changed                                             func()
	page, previousPage, query, notice                   string
	history                                             []string
	pageScroll                                          map[string]int
	results, tracks, artistTracks                       []domain.Track
	searchDiagnostics                                   map[string]searchDiagnostic
	explanation                                         []string
	searchIndex                                         []searchEntry
	searchRevision                                      uint64
	searchIndexPending                                  bool
	searchResultsRevision                               uint64
	searchRankKey                                       searchRankKey
	searchRanked                                        []domain.Track
	searchRankPending                                   bool
	rankKey                                             recommendationKey
	rankedTracks                                        []domain.Track
	rankedAt                                            time.Time
	rankPending                                         bool
	discovered                                          []domain.Track
	discoveryCancel                                     context.CancelFunc
	discoveryAt                                         time.Time
	discoveryRevision                                   uint64
	waveRankKey                                         recommendationKey
	waveArtists                                         []string
	discoveryKey                                        string
	discoveryID                                         uint64
	artist                                              string
	autoPlayArtist                                      string
	artistInfo                                          *online.ArtistInfo
	activeTrack                                         domain.Track
	hasActive                                           bool
	lyric                                               *lyrics.Record
	lyricLines                                          []lyricLine
	lyricTrack                                          domain.Track
	lyricLoading, searching, loading, scanning, wave    bool
	lyricFollow                                         bool
	artistLoading, artistInfoLoading                    bool
	position, duration                                  float64
	levels                                              [64]float64
	scroll                                              int
	searchCancel, loadCancel, artistCancel, lyricCancel context.CancelFunc
	scanCancel                                          context.CancelFunc
	loadID, searchID, artistID, lyricID, scanID         int
	restored                                            player.Session
	failedTracks                                        map[string]bool
	savedPending                                        map[string]bool
}

func newModel(root string, post func(func()), changed func()) (*model, error) {
	if err := os.MkdirAll(root, 0700); err != nil {
		return nil, err
	}
	settings, err := preferences.Open(filepath.Join(root, "settings.json"))
	if err != nil {
		return nil, err
	}
	stats, err := listening.Open(filepath.Join(root, "listening.json"))
	if err != nil {
		return nil, err
	}
	m := &model{root: root, settings: settings, stats: stats, local: library.NewCatalog(), remote: online.NewCatalog(), lyricProvider: lyrics.NewProvider(), queue: player.NewQueue(), sessions: player.NewSessionStore(filepath.Join(root, "session.json")), post: post, changed: changed, page: "home", pageScroll: make(map[string]int)}
	m.sessionWriter = storage.NewSessionWriter(m.sessions)
	m.statsWriter = storage.NewSerialWriter(post)
	m.settingsWriter = storage.NewSerialWriter(post)
	_ = m.queue.SetVolume(settings.Snapshot().Volume)
	m.restored, _ = m.sessions.Load()
	return m, nil
}

func (m *model) scan() {
	if m.scanCancel != nil {
		m.scanCancel()
	}
	m.scanID++
	id := m.scanID
	ctx, cancel := context.WithCancel(context.Background())
	m.scanCancel = cancel
	folders := append([]string(nil), m.settings.SnapshotPreferences().MusicFolders...)
	m.scanning = len(folders) > 0
	m.changed()
	go func() {
		var found []domain.Track
		var scanned []string
		for _, folder := range folders {
			if ctx.Err() != nil {
				return
			}
			tracks, err := library.ScanWithDeferredArtwork(ctx, folder)
			if err != nil {
				continue
			}
			scanned = append(scanned, folder)
			found = append(found, tracks...)
		}
		if ctx.Err() != nil {
			return
		}
		m.post(func() {
			if id != m.scanID || ctx.Err() != nil {
				return
			}
			cancel()
			m.scanCancel = nil
			for _, folder := range scanned {
				m.local.ForgetRoot(folder)
			}
			m.local.Upsert(found)
			m.local.Upsert(m.settings.Snapshot().SavedOnlineTracks)
			m.applyLikes()
			m.scanning = false
			if len(m.restored.State.Queue) > 0 {
				m.restored.State = resolveSessionQueue(m.restored.State, m.local.Get)
				m.local.Upsert(m.restored.State.Queue)
				if m.queue.Restore(m.restored.State) == nil {
					state := m.queue.Snapshot()
					if state.CurrentIndex >= 0 && state.CurrentIndex < len(state.Queue) {
						m.activeTrack, m.hasActive = state.Queue[state.CurrentIndex], true
					}
					m.position = state.Position
					m.wave = m.restored.Wave
					m.waveArtists = m.restored.WaveArtists
					if t, ok := m.current(); ok {
						m.duration = float64(t.DurationSeconds)
					}
				}
				m.restored = player.Session{}
			}
			m.refreshTracks()
			m.changed()
		})
	}()
}

func (m *model) applyLikes() {
	liked := map[string]bool{}
	for _, id := range m.settings.SnapshotPreferences().LikedTrackIDs {
		liked[id] = true
	}
	m.local.SetLikedIDs(liked)
}

func (m *model) current() (domain.Track, bool) {
	t := m.activeTrack
	if m.hasActive && m.stats != nil {
		t.Disliked = m.stats.IsDisliked(t.ID)
	}
	return t, m.hasActive
}

func (m *model) goPage(page string) {
	// Navigation from the visible page behind the lyrics drawer should
	// preserve that page as the history entry.
	if m.page == "lyrics" && page != "back" && page != "lyrics" {
		base := m.previousPage
		if base == "" || base == "lyrics" {
			base = "home"
		}
		if n := len(m.history); n > 0 && m.history[n-1] == base {
			m.history = m.history[:n-1]
		}
		m.pageScroll["lyrics"] = m.scroll
		m.page, m.scroll = base, m.pageScroll[base]
	}
	if page == "back" {
		page = "home"
		if n := len(m.history); n > 0 {
			page = m.history[n-1]
			m.history = m.history[:n-1]
		}
	} else if page != m.page {
		m.pushHistory(m.page)
	}
	if page != m.page {
		m.pageScroll[m.page] = m.scroll
		m.previousPage = m.page
		m.page = page
		m.scroll = m.pageScroll[page]
	}
	if page == "lyrics" && m.hasActive {
		// A track may have changed while the lyrics page was in history.
		m.followLyricsFor(m.activeTrack, false)
	}
	m.notice = ""
	m.refreshTracks()
	if page == "wave" {
		m.discoverRecommendations()
	}
	m.changed()
}

// Keep navigation useful during long listening sessions without growing forever.
func (m *model) pushHistory(page string) {
	const limit = 64
	if len(m.history) == limit {
		copy(m.history, m.history[1:])
		m.history[limit-1] = page
		return
	}
	m.history = append(m.history, page)
}

func normalizeText(s string) string { return strings.ToLower(strings.Join(strings.Fields(s), " ")) }

func searchText(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, s)
}

type searchMatcher struct {
	query   string
	fields  []string
	filters searchquery.Query
}

func newSearchMatcher(query string) searchMatcher {
	filters := searchquery.Parse(query)
	m := searchMatcher{query: searchText(filters.Text), filters: filters}
	fields := strings.Fields(filters.Text)
	if len(fields) > 1 {
		for _, field := range fields {
			if token := searchText(field); token != "" {
				m.fields = append(m.fields, token)
			}
		}
	}
	return m
}

func (m searchMatcher) score(t domain.Track) int {
	if !m.filters.MatchesFields(t) {
		return 0
	}
	if m.query == "" && (m.filters.HasAuthor || m.filters.HasSong) {
		return 100
	}
	return m.scoreText(searchText(t.Artist), searchText(t.Title), searchText(t.Album))
}

func (m searchMatcher) scoreText(artist, title, album string) int {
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

func searchRelevance(t domain.Track, query string) int {
	return newSearchMatcher(query).score(t)
}

func matches(t domain.Track, q string) bool {
	return strings.TrimSpace(q) == "" || searchRelevance(t, q) > 0
}

// Merge local and online matches before sorting, keeping the playable copy of
// duplicate recordings. Local matches retain priority when quality is equal.
func mergeSearchResults(local, online []domain.Track, query string) []domain.Track {
	if strings.TrimSpace(query) == "" {
		return local
	}
	return mergeIndexedSearchResults(indexSearchTracks(local), online, query)
}

func (m *model) refreshTracks() {
	// These pages do not draw a track list. Keep the underlying list for back
	// navigation without copying or sorting the whole library on every update.
	switch m.page {
	case "lyrics", "full", "settings", "themes", "languages", "quick-actions", "outputs", "profile", "qr", "statistics", "diagnostics", "why":
		return
	}
	if m.page == "home" || m.page == "wave" {
		m.refreshRecommendations()
		return
	}
	var disliked map[string]bool
	if m.stats != nil {
		disliked = m.stats.DislikedIDs()
	}
	markDislikes := func(tracks []domain.Track) {
		for i := range tracks {
			tracks[i].Disliked = disliked[tracks[i].ID]
		}
	}
	if m.page == "search" {
		m.tracks = m.searchTracks()
		markDislikes(m.tracks)
		liked := make(map[string]bool)
		for _, id := range m.settings.SnapshotPreferences().LikedTrackIDs {
			liked[id] = true
		}
		for i := range m.tracks {
			m.tracks[i].Liked = liked[m.tracks[i].ID]
		}
		return
	}
	switch m.page {
	case "queue":
		m.tracks = m.queue.Snapshot().Queue
		markDislikes(m.tracks)
		liked := make(map[string]bool)
		for _, id := range m.settings.SnapshotPreferences().LikedTrackIDs {
			liked[id] = true
		}
		for i := range m.tracks {
			m.tracks[i].Liked = liked[m.tracks[i].ID]
		}
		return
	case "artist":
		m.tracks = append([]domain.Track(nil), m.artistTracks...)
		markDislikes(m.tracks)
		return
	}
	all := m.local.All()
	markDislikes(all)
	cfg := m.settings.SnapshotPreferences()
	liked := make(map[string]bool, len(cfg.LikedTrackIDs))
	for _, id := range cfg.LikedTrackIDs {
		liked[id] = true
	}
	for i := range all {
		all[i].Liked = liked[all[i].ID]
	}
	switch m.page {
	case "liked":
		m.tracks = nil
		for _, t := range all {
			if t.Liked {
				m.tracks = append(m.tracks, t)
			}
		}
	default:
		m.tracks = all
	}
	markDislikes(m.tracks)
}

func contains(values []string, value string) bool {
	for _, v := range values {
		if v == value {
			return true
		}
	}
	return false
}
func trackKey(t domain.Track) string { return normalizeText(t.Title) + "|" + normalizeText(t.Artist) }

func (m *model) search(q string) {
	m.query = q
	m.results = nil
	m.searchResultsRevision++
	m.scroll = 0
	m.searchID++
	m.searchDiagnostics = make(map[string]searchDiagnostic)
	id := m.searchID
	if m.searchCancel != nil {
		m.searchCancel()
	}
	if m.page != "search" {
		m.pushHistory(m.page)
		m.page = "search"
	}
	m.refreshTracks()
	m.searching = len([]rune(strings.TrimSpace(q))) >= 2
	m.changed()
	if len([]rune(strings.TrimSpace(q))) < 2 {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	m.searchCancel = cancel
	filters := searchquery.Parse(q)
	if !filters.Valid() {
		m.searching = false
		return
	}
	m.searching = true
	go func() {
		select {
		case <-ctx.Done():
			return
		case <-time.After(300 * time.Millisecond):
		}
		sources := []string{"zaycev", "audius", "archive", "commons"}
		started := time.Now()
		parts := make([][]domain.Track, len(sources))
		remaining, failures := len(sources), 0
		matcher := newSearchMatcher(q)
		// All calls to apply run on the UI thread through post.
		apply := func(i int, tracks []domain.Track, finished bool, err error) {
			if id != m.searchID || ctx.Err() != nil {
				return
			}
			parts[i] = append(parts[i], tracks...)
			m.searchDiagnostics[sources[i]] = searchDiagnostic{Count: len(parts[i]), Elapsed: time.Since(started), Done: finished, Failed: err != nil}
			if finished {
				remaining--
				if err != nil {
					failures++
				}
			}
			m.results = nil
			m.searchResultsRevision++
			scores := make(map[string]int)
			for _, part := range parts {
				for _, track := range part {
					if _, seen := scores[track.ID]; seen {
						continue
					}
					if score := matcher.score(track); score > 0 {
						scores[track.ID] = score
						m.results = append(m.results, track)
					}
				}
			}
			sort.SliceStable(m.results, func(i, j int) bool { return scores[m.results[i].ID] > scores[m.results[j].ID] })
			m.searching = remaining > 0
			// Results remain available when returning to search. Avoid rebuilding
			// unrelated pages while a background source finishes.
			if m.page == "search" || m.page == "diagnostics" {
				if failures == len(sources) {
					m.notice = tr("searchFailed", m.settings.SnapshotPreferences().Language)
				}
				m.refreshTracks()
				m.changed()
			}
		}
		for i, source := range sources {
			go func(i int, source string) {
				if source == "zaycev" && (filters.HasAuthor || (!filters.HasSong && filters.Text != "")) {
					batch := batch.New(m.post, func(page []domain.Track) { apply(i, page, false, nil) })
					artist := filters.Text
					if filters.HasAuthor {
						artist = filters.Author
					}
					tracks, found, err := m.remote.SearchZaycevArtistPages(ctx, artist, batch.Add)
					batch.Finish(ctx.Err() == nil)
					if found {
						tracks = nil // artist pages were already published
					}
					// SearchSource uses this same provider. Retrying it here would
					// double the delay whenever the provider is unavailable.
					m.post(func() { apply(i, tracks, true, err) })
					return
				}
				tracks, err := m.remote.SearchSource(ctx, filters.RemoteText(), source)
				m.post(func() { apply(i, tracks, true, err) })
			}(i, source)
		}
	}()
}

func (m *model) addFolder(folder string) {
	if folder == "" {
		return
	}
	origin := m.page
	m.writeSetting(func(s *preferences.Settings) {
		if !contains(s.MusicFolders, folder) {
			s.MusicFolders = append(s.MusicFolders, folder)
		}
	}, func(err error) {
		if err != nil {
			m.fail(err)
			return
		}
		m.scan()
		if m.page == origin {
			m.goPage("library")
		}
	})
}

func (m *model) fail(err error) {
	if err != nil {
		log.Printf("operation failed: %v", err)
		m.notice = tr("operationFailed", m.settings.SnapshotPreferences().Language)
		m.changed()
	}
}

func (m *model) like(t domain.Track) {
	var liked bool
	m.writeSetting(func(s *preferences.Settings) {
		liked = !contains(s.LikedTrackIDs, t.ID)
		var ids []string
		for _, id := range s.LikedTrackIDs {
			if id != t.ID {
				ids = append(ids, id)
			}
		}
		if liked {
			ids = append(ids, t.ID)
		}
		s.LikedTrackIDs = ids
		if t.Path == "" {
			var saved []domain.Track
			for _, x := range s.SavedOnlineTracks {
				if x.ID != t.ID {
					saved = append(saved, x)
				}
			}
			if liked || m.stats.Stats(t.ID).PlayCount > 0 {
				t.Liked = liked
				saved = append(saved, t)
			}
			s.SavedOnlineTracks = saved
		}
	}, func(err error) {
		if err != nil {
			m.fail(err)
			return
		}
		t.Liked = liked
		if m.hasActive && m.activeTrack.ID == t.ID {
			m.activeTrack.Liked = liked
		}
		m.local.Upsert([]domain.Track{t})
		m.refreshTracks()
		m.changed()
	})
}

// Settings may contain a large feature library. Serialize UI writes in the
// background while applying their completion on the UI thread.
func (m *model) writeSetting(change func(*preferences.Settings), done func(error)) {
	if m.closing {
		return
	}
	complete := func(err error) {
		if !m.closing && done != nil {
			done(err)
		}
	}
	write := func() error { return m.settings.Update(change) }
	if m.settingsWriter != nil {
		m.settingsWriter.Submit(write, complete)
	} else {
		complete(write())
	}
}

func (m *model) dislike(t domain.Track) {
	m.writeStats(func() error { return m.stats.ToggleDisliked(t) }, func(err error) {
		if err != nil {
			m.fail(err)
			return
		}
		if m.stats.IsDisliked(t.ID) {
			wasCurrent := m.hasActive && m.activeTrack.ID == t.ID
			wasPlaying := m.queue.Status().IsPlaying
			upcoming := m.queue.Upcoming(1)
			next, changed := m.queue.Remove(t.ID)
			if wasCurrent && changed {
				if len(upcoming) > 0 && next.ID != "" {
					m.start(next, 0, wasPlaying)
				} else {
					if m.loadCancel != nil {
						m.loadCancel()
					}
					m.loadID++
					m.finishPlayback()
					m.hasActive = false
					m.activeTrack = domain.Track{}
					m.duration = 0
				}
			} else {
				m.refreshPrefetch()
				m.save()
			}
		}
		m.refreshTracks()
		m.changed()
	})
}

func (m *model) writeStats(write func() error, done func(error)) {
	if m.closing {
		return
	}
	complete := func(err error) {
		if !m.closing && done != nil {
			done(err)
		}
	}
	if m.statsWriter != nil {
		m.statsWriter.Submit(write, complete)
	} else {
		complete(write())
	}
}

func (m *model) play(t domain.Track, list []domain.Track) {
	m.playAt(t, list, 0)
}

func (m *model) playAt(t domain.Track, list []domain.Track, position float64) {
	if m.stats != nil && m.stats.IsDisliked(t.ID) {
		return
	}
	if m.stats != nil {
		filtered := make([]domain.Track, 0, len(list))
		for _, item := range list {
			if !m.stats.IsDisliked(item.ID) {
				filtered = append(filtered, item)
			}
		}
		list = filtered
	}
	// An explicit selection takes precedence over a session still being restored.
	m.restored = player.Session{}
	m.failedTracks = nil
	found := false
	for _, item := range list {
		if item.ID == t.ID {
			found = true
			break
		}
	}
	if !found {
		list = []domain.Track{t}
	}
	if err := m.queue.Replace(list, t.ID); err != nil {
		m.fail(err)
		return
	}
	m.start(t, position, true)
}

func (m *model) start(t domain.Track, pos float64, play bool) {
	if m.stats != nil && m.stats.IsDisliked(t.ID) {
		if next, ok := m.queue.SkipFailed(m.stats.DislikedIDs()); ok {
			if !play && m.queue.Status().IsPlaying {
				m.queue.TogglePlayback()
			}
			m.start(next, 0, play)
			return
		}
		if m.loadCancel != nil {
			m.loadCancel()
		}
		m.loadID++
		m.hasActive = false
		m.activeTrack = domain.Track{}
		m.finishPlayback()
		return
	}
	trackChanged := !m.hasActive || m.activeTrack.ID != t.ID
	if m.stats != nil {
		t.Disliked = m.stats.IsDisliked(t.ID)
	}
	m.activeTrack, m.hasActive = t, true
	if trackChanged && m.wave {
		m.waveArtists = recommend.AdvanceWaveArtists(m.waveArtists, t)
		m.refreshRecommendations()
		m.discoverRecommendations()
	} else if !m.wave {
		m.waveArtists = nil
	}
	if m.loadCancel != nil {
		m.loadCancel()
	}
	m.loadID++
	id := m.loadID
	if m.audio != nil {
		m.audio.stop()
	}
	m.position = pos
	// Streaming seeks reopen the source; persist the requested position before
	// the asynchronous load completes.
	m.queue.SetPosition(t.ID, pos)
	m.duration = float64(t.DurationSeconds)
	m.followLyricsFor(t, trackChanged)
	m.levels = [64]float64{}
	m.loading = true
	m.notice = ""
	m.save()
	m.changed()
	ctx, cancel := context.WithCancel(context.Background())
	m.loadCancel = cancel
	var prepared *prefetchJob
	if m.prefetch != nil {
		prepared = m.prefetch.claim(t.ID)
		if prepared != nil && pos != 0 {
			prepared.discard()
			prepared = nil
		}
		if m.queue.Status().IsPlaying {
			m.prefetch.retain(m.queue.Upcoming(player.PrefetchTrackCount))
		} else {
			m.prefetch.retain(nil)
		}
	}
	go func() {
		var source *pcmSource
		var err error
		if prepared != nil {
			source, err = prepared.wait(ctx)
		}
		if source == nil && ctx.Err() == nil {
			source, err = retryAudioOpen(ctx, func() (*pcmSource, error) {
				return m.openTrack(ctx, t, pos)
			})
		}
		m.post(func() {
			if id != m.loadID || ctx.Err() != nil {
				if source != nil {
					_ = source.decoder.Close()
				}
				return
			}
			m.loading = false
			if err != nil {
				m.handlePlaybackFailure(t, err, play)
				return
			}
			if m.audio == nil {
				source.decoder.Close()
				m.pauseAfterFailure()
				m.fail(errors.New("audio output unavailable"))
				return
			}
			cfg := m.settings.SnapshotPreferences()
			if err = m.audio.start(source, pos, cfg.Volume, play); err != nil {
				m.pauseAfterFailure()
				m.fail(err)
				return
			}
			m.refreshPrefetch()
			if play {
				at := time.Now()
				m.writeStats(func() error { return m.stats.RecordPlay(t, at) }, func(err error) {
					if err != nil {
						log.Printf("record listening: %v", err)
						return
					}
					m.refreshTracks()
					m.changed()
				})
				if t.Path == "" && t.StreamURL != "" {
					m.rememberOnline(t)
				}
			}
			m.refreshTracks()
			m.changed()
		})
	}()
}

func (m *model) refreshPrefetch() {
	if !m.queue.Status().IsPlaying || m.closing {
		if m.prefetch != nil {
			m.prefetch.update(nil)
		}
		return
	}
	if m.prefetch == nil {
		m.prefetch = &trackPrefetch{open: func(ctx context.Context, t domain.Track) (*pcmSource, error) {
			return m.openTrack(ctx, t, 0)
		}}
	}
	m.prefetch.update(m.queue.Upcoming(player.PrefetchTrackCount))
}

func (m *model) handlePlaybackFailure(t domain.Track, err error, tryNext bool) {
	log.Printf("playback failed for track %q: %s", t.ID, playbackFailureReason(err))
	if tryNext {
		if m.failedTracks == nil {
			m.failedTracks = make(map[string]bool)
		}
		m.failedTracks[t.ID] = true
		if next, ok := m.queue.SkipFailed(m.failedTracks); ok {
			m.start(next, 0, true)
			return
		}
	}
	if m.audio != nil {
		m.audio.stop()
	}
	m.pauseAfterFailure()
	m.fail(err)
}

// URL errors may contain signed stream addresses. Log the cause without the URL.
func playbackFailureReason(err error) string {
	var requestError *url.Error
	for errors.As(err, &requestError) {
		err = requestError.Err
	}
	if err == nil {
		return "unknown error"
	}
	return err.Error()
}

func (m *model) pauseAfterFailure() {
	if m.queue.Status().IsPlaying {
		m.queue.TogglePlayback()
	}
	m.refreshPrefetch()
	m.save()
}

// Replaying after the queue ends should start at zero, even when autoplay is off.
func (m *model) finishPlayback() {
	if m.audio != nil {
		m.audio.stop()
	}
	if m.queue.Status().IsPlaying {
		m.queue.TogglePlayback()
	}
	m.refreshPrefetch()
	if t, ok := m.current(); ok {
		m.queue.SetPosition(t.ID, 0)
	}
	m.position = 0
	m.levels = [64]float64{}
	m.loading = false
	m.save()
	m.changed()
}

func (m *model) rememberOnline(t domain.Track) {
	m.local.Upsert([]domain.Track{t})
	if m.settings.HasSavedOnlineTrack(t.ID) || m.savedPending[t.ID] {
		return
	}
	if m.savedPending == nil {
		m.savedPending = make(map[string]bool)
	}
	m.savedPending[t.ID] = true
	m.writeSetting(func(s *preferences.Settings) {
		for _, saved := range s.SavedOnlineTracks {
			if saved.ID == t.ID {
				return
			}
		}
		s.SavedOnlineTracks = append(s.SavedOnlineTracks, t)
	}, func(err error) {
		delete(m.savedPending, t.ID)
		if err != nil {
			m.fail(err)
		}
	})
}

func (m *model) toggle() {
	if m.loading {
		return
	}
	t, ok := m.current()
	if !ok {
		return
	}
	if m.audio == nil || m.audio.source == nil {
		if !m.queue.Status().IsPlaying {
			m.queue.TogglePlayback()
		}
		m.start(t, m.position, true)
		return
	}
	m.audio.toggle()
	m.queue.TogglePlayback()
	m.refreshPrefetch()
	m.save()
	m.changed()
}

func (m *model) step(previous bool) {
	if m.loading && m.loadCancel != nil {
		m.loadCancel()
	}
	var t domain.Track
	var err error
	if previous {
		t, err = m.queue.Previous()
	} else {
		t, err = m.queue.Next()
	}
	if err != nil {
		return
	}
	if !m.queue.Status().IsPlaying {
		m.finishPlayback()
		return
	}
	m.start(t, 0, true)
}

func (m *model) tick() {
	if m.audio == nil || m.audio.source == nil {
		return
	}
	pos, dur, done, levels := m.audio.status()
	m.position = pos
	m.duration = dur
	m.levels = levels
	if t, ok := m.current(); ok {
		// A track that plays successfully for a while starts a new recovery cycle.
		if pos >= 10 {
			m.failedTracks = nil
		}
		if samples := m.audio.source.takeSamples(); len(samples) >= 2048 {
			m.analyse(t.ID, samples)
		}
		_ = m.queue.SetPosition(t.ID, pos)
	}
	if done {
		if err := m.audio.takeFailure(); err != nil {
			if t, ok := m.current(); ok {
				m.handlePlaybackFailure(t, err, true)
				return
			}
		}
		if !m.settings.SnapshotPreferences().Autoplay && !m.wave {
			m.finishPlayback()
			return
		}
		m.step(false)
		return
	}
}

func (m *model) analyse(id string, samples []float32) {
	if m.settings.HasTrackFeatures(id, audiofeatures.FeatureCount) {
		return
	}
	go func() {
		audioAnalysisSlot <- struct{}{}
		features := extractBackgroundFeatures(samples)
		<-audioAnalysisSlot
		if len(features) != audiofeatures.FeatureCount {
			return
		}
		// Serialising the feature library can be expensive. Keep disk work off
		// the UI thread; readers continue to see the last committed settings.
		if err := m.settings.Update(func(s *preferences.Settings) {
			if s.TrackFeatures == nil {
				s.TrackFeatures = make(map[string][]float32)
			}
			if len(s.TrackFeatures[id]) == audiofeatures.FeatureCount {
				return
			}
			if len(s.TrackFeatures) >= 1500 {
				for k := range s.TrackFeatures {
					delete(s.TrackFeatures, k)
					break
				}
			}
			s.TrackFeatures[id] = features
			recordAudioProfile(s, features)
		}); err != nil {
			log.Printf("save audio features: %v", err)
		}
	}()
}

// recordAudioProfile incorporates one measured track into the saved profile.
func recordAudioProfile(s *preferences.Settings, features []float32) {
	if !audiofeatures.Valid(features) {
		return
	}
	count := max(0, min(s.AudioProfileSamples, 100))
	if !audiofeatures.Valid(s.AudioProfile) {
		count = 0
	} else if count == 0 {
		// Older imports saved the vector without a sample count.
		count = 1
	}
	if count == 0 {
		s.AudioProfile = append([]float32(nil), features...)
	} else {
		weight := float32(1) / float32(count+1)
		for i := range features {
			s.AudioProfile[i] += (features[i] - s.AudioProfile[i]) * weight
		}
	}
	s.AudioProfileSamples = min(count+1, 100)
}

func (m *model) seek(fraction float64) {
	if m.audio == nil || m.duration <= 0 {
		return
	}
	fraction = max(0, min(1, fraction))
	pos := fraction * m.duration
	if m.audio.source != nil && m.audio.source.network != nil {
		t, ok := m.current()
		if ok {
			m.start(t, pos, m.queue.Status().IsPlaying)
		}
		return
	}
	if err := m.audio.seek(pos); err != nil {
		m.fail(err)
		return
	}
	m.position = pos
	if t, ok := m.current(); ok {
		_ = m.queue.SetPosition(t.ID, pos)
	}
	m.save()
	m.changed()
}

func (m *model) save() {
	session := player.Session{State: m.queue.Snapshot(), Wave: m.wave, WaveArtists: m.waveArtists}
	if m.sessionWriter != nil {
		m.sessionWriter.Save(session)
	} else if err := m.sessions.Save(session); err != nil {
		log.Printf("save playback session: %v", err)
	}
}

func (m *model) savePosition(id string, position float64) {
	if m.sessionWriter != nil {
		m.sessionWriter.Position(id, position)
	} else if err := m.sessions.SavePosition(id, position); err != nil {
		log.Printf("save playback position: %v", err)
	}
}

func (m *model) setVolume(v float64) {
	v = max(0, min(1, v))
	_ = m.queue.SetVolume(v)
	if m.audio != nil {
		m.audio.setVolume(v)
	}
}

func (m *model) saveVolume() {
	v := m.queue.Status().Volume
	m.writeSetting(func(s *preferences.Settings) { s.Volume = v }, func(err error) {
		if err != nil {
			m.fail(err)
		}
	})
}

func (m *model) openLyrics() {
	t, ok := m.current()
	if !ok {
		return
	}
	m.openLyricsFor(t)
}

func (m *model) openLyricsFor(t domain.Track) {
	current, ok := m.current()
	m.lyricFollow = ok && t.ID != "" && current.ID == t.ID
	if m.page == "lyrics" {
		m.scroll = 0
	}
	m.requestLyrics(t)
	m.goPage("lyrics")
}

func (m *model) followLyricsFor(t domain.Track, trackChanged bool) {
	if m.page == "lyrics" && trackChanged {
		m.lyricFollow = true
	}
	if m.page == "lyrics" && m.lyricFollow && t.ID != "" && m.lyricTrack.ID != t.ID {
		m.requestLyrics(t)
		m.scroll = 0
	}
}

// Replacing a request invalidates its result even if the provider ignores
// cancellation. Track changes must never publish the previous song's text.
func (m *model) requestLyrics(t domain.Track) {
	if m.lyricCancel != nil {
		m.lyricCancel()
	}
	m.lyric = nil
	m.lyricLines = nil
	m.lyricTrack = t
	m.pageScroll["lyrics"] = 0
	m.lyricLoading = true
	m.lyricID++
	id := m.lyricID
	ctx, cancel := context.WithCancel(context.Background())
	m.lyricCancel = cancel
	duration := t.DurationSeconds
	if t.ID == m.queue.Status().CurrentID && m.duration > 0 {
		duration = int(m.duration)
	}
	go func() {
		r, err := m.lyricProvider.Lookup(ctx, lyrics.Query{Title: t.Title, Artist: t.Artist, Album: t.Album, Duration: duration})
		m.post(func() {
			if id != m.lyricID || ctx.Err() != nil {
				return
			}
			m.lyric = r
			m.lyricLines = lyricLines(r)
			m.lyricLoading = false
			if err != nil {
				log.Printf("lyrics lookup: %v", err)
			}
			m.changed()
		})
	}()
}

func (m *model) openArtist(name string) {
	name = strings.TrimSpace(name)
	if name == "" {
		return
	}
	if m.artistCancel != nil {
		m.artistCancel()
	}
	m.artist = name
	m.artistInfo = nil
	m.artistInfoLoading = true
	m.artistTracks = nil
	add := func(tracks []domain.Track) {
		m.artistTracks = mergeArtistTracks(m.artistTracks, tracks, name)
	}
	add(m.tracks)
	add(m.results)
	add(m.local.All())
	m.artistLoading = true
	m.artistID++
	id := m.artistID
	m.pageScroll["artist"] = 0
	if m.page == "artist" {
		m.scroll = 0
	}
	m.goPage("artist")
	ctx, cancel := context.WithCancel(context.Background())
	m.artistCancel = cancel
	lang := m.settings.SnapshotPreferences().Language
	go func() {
		info, _ := m.remote.LookupArtist(ctx, name, lang)
		m.post(func() {
			if id != m.artistID || ctx.Err() != nil {
				return
			}
			m.artistInfo = info
			m.artistInfoLoading = false
			if m.page == "artist" {
				m.changed()
			}
		})
	}()
	sources := []string{"zaycev", "audius", "archive", "commons"}
	remaining := len(sources) // Updated on the UI thread through post.
	for _, source := range sources {
		go func(source string) {
			var tracks []domain.Track
			if source == "zaycev" {
				batch := batch.New(m.post, func(page []domain.Track) {
					if id == m.artistID && ctx.Err() == nil {
						add(page)
						m.refreshArtistPage()
					}
				})
				result, found, _ := m.remote.SearchZaycevArtistPages(ctx, name, batch.Add)
				batch.Finish(ctx.Err() == nil)
				if !found {
					tracks = result
				}
			} else {
				tracks, _ = m.remote.SearchSource(ctx, name, source)
			}
			m.post(func() {
				if id != m.artistID || ctx.Err() != nil {
					return
				}
				add(tracks)
				remaining--
				m.artistLoading = remaining > 0
				m.refreshArtistPage()
			})
		}(source)
	}
}

// Keep background artist results available for back navigation without
// rebuilding the currently visible page for every provider response.
func (m *model) refreshArtistPage() {
	if !m.artistLoading && m.autoPlayArtist != "" {
		name := m.autoPlayArtist
		m.autoPlayArtist = ""
		if strings.EqualFold(name, m.artist) {
			m.playArtistTracks()
		}
	}
	if m.page == "artist" {
		m.refreshTracks()
		m.changed()
	}
}

func (m *model) playArtistTracks() {
	var tracks []domain.Track
	for _, t := range m.artistTracks {
		if !t.Preview && (t.Path != "" || t.StreamURL != "") {
			tracks = append(tracks, t)
		}
	}
	if len(tracks) == 0 {
		log.Printf("no playable full tracks found for artist %q", m.artist)
		return
	}
	m.wave = false
	m.queue.SetOptions(false, false)
	m.play(tracks[0], tracks)
}

// Prefer a playable result over a page-only result for the same recording.
func mergeArtistTracks(existing, incoming []domain.Track, name string) []domain.Track {
	index := make(map[string]int, len(existing)+len(incoming))
	for i, t := range existing {
		index[trackKey(t)] = i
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
		key := trackKey(t)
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

func (m *model) exportProfile(done func(profile.EncryptedQR, error)) {
	cfg := m.settings.SnapshotPreferences()
	s := m.profileSignals(cfg)
	artists, genres := m.profilePreferences(cfg)
	go func() {
		b := profile.Bundle{ProfileName: profile.LimitName(cfg.ProfileName), PreferredArtists: preferenceKeys(artists), PreferredGenres: preferenceKeys(genres), ArtistPlays: s.ArtistPlays, GenrePlays: s.GenrePlays, LanguagePlays: s.LanguagePlays, AudioFeatures: cfg.AudioProfile}
		raw, err := b.Marshal()
		var qr profile.EncryptedQR
		if err == nil {
			qr, err = profile.EncryptQR(raw)
		}
		m.post(func() { done(qr, err) })
	}()
}

// Keep imported preferences when re-exporting a profile, and include local likes.
func (m *model) profilePreferences(cfg preferences.Settings) (map[string]bool, map[string]bool) {
	artists, genres := make(map[string]bool), make(map[string]bool)
	add := func(values map[string]bool, name string) {
		if key := strings.ToLower(strings.TrimSpace(name)); key != "" {
			values[key] = true
		}
	}
	var imported profile.Bundle
	if json.Unmarshal([]byte(cfg.ImportedProfile), &imported) == nil && imported.Schema == profile.Schema {
		for _, name := range imported.PreferredArtists {
			add(artists, name)
		}
		for _, name := range imported.PreferredGenres {
			add(genres, name)
		}
	}
	for _, id := range cfg.LikedTrackIDs {
		if track, ok := m.local.Get(id); ok {
			for _, name := range domain.ArtistNames(track) {
				add(artists, name)
			}
			add(genres, track.Genre)
		}
	}
	return artists, genres
}

func preferenceKeys(values map[string]bool) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// Imported listening history contributes to recommendations and future transfers.
func (m *model) profileSignals(cfg preferences.Settings) listening.Signals {
	s := m.stats.Signals(time.Now())
	var imported profile.Bundle
	if cfg.ImportedProfile == "" || json.Unmarshal([]byte(cfg.ImportedProfile), &imported) != nil || imported.Schema != profile.Schema {
		return s
	}
	s.ArtistPlays = mergeCounts(s.ArtistPlays, imported.ArtistPlays)
	s.GenrePlays = mergeCounts(s.GenrePlays, imported.GenrePlays)
	s.LanguagePlays = mergeLanguageCounts(s.LanguagePlays, imported.LanguagePlays)
	return s
}

func mergeCounts(a, b map[string]int) map[string]int {
	out := make(map[string]int, len(a)+len(b))
	for _, counts := range []map[string]int{a, b} {
		for key, count := range counts {
			key = normalizeText(key)
			if key != "" && count > 0 {
				out[key] += min(count, 1_000_000)
			}
		}
	}
	return out
}

func mergeLanguageCounts(groups ...map[string]int) map[string]int {
	result := make(map[string]int)
	for _, counts := range groups {
		for value, count := range counts {
			if key := domain.LanguageKey(value); key != "" && count > 0 {
				result[key] = min(1_000_000, result[key]+min(count, 1_000_000))
			}
		}
	}
	return result
}

func languageStats(counts map[string]int, lang string) []string {
	counts = mergeLanguageCounts(counts)
	keys := make([]string, 0, len(counts))
	for key, count := range counts {
		if key != "" && count > 0 {
			keys = append(keys, key)
		}
	}
	sort.Slice(keys, func(i, j int) bool {
		if counts[keys[i]] == counts[keys[j]] {
			return keys[i] < keys[j]
		}
		return counts[keys[i]] > counts[keys[j]]
	})
	var result []string
	for _, key := range keys[:min(5, len(keys))] {
		result = append(result, fmt.Sprintf("%s · %d", domain.LanguageName(key, lang), counts[key]))
	}
	return result
}

func profileStats(counts map[string]int) []string {
	keys := make([]string, 0, len(counts))
	for key, count := range counts {
		if key != "" && count > 0 {
			keys = append(keys, key)
		}
	}
	sort.Slice(keys, func(i, j int) bool {
		if counts[keys[i]] == counts[keys[j]] {
			return keys[i] < keys[j]
		}
		return counts[keys[i]] > counts[keys[j]]
	})
	result := make([]string, 0, min(5, len(keys)))
	for _, key := range keys[:min(5, len(keys))] {
		result = append(result, fmt.Sprintf("%s · %d", key, counts[key]))
	}
	return result
}

func (m *model) importProfile(payload, code string, done func(error)) {
	go func() {
		raw, err := profile.DecryptQR(strings.TrimSpace(payload), strings.TrimSpace(code))
		var b profile.Bundle
		if err == nil {
			err = json.Unmarshal([]byte(raw), &b)
		}
		if err == nil {
			err = m.settings.Update(func(s *preferences.Settings) {
				s.ProfileName = b.ProfileName
				s.AudioProfile = append([]float32(nil), b.AudioFeatures...)
				s.AudioProfileSamples = 0
				if len(s.AudioProfile) == audiofeatures.FeatureCount {
					s.AudioProfileSamples = 1
				}
				s.ImportedProfile = raw
			})
		}
		m.post(func() { done(err) })
	}()
}
