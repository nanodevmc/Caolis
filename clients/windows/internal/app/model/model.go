package model

import (
	lyrictext "github.com/nanodevmc/caolis/windows/internal/app/lyrictext"
)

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
	"github.com/nanodevmc/caolis/windows/internal/app/localize"
	"github.com/nanodevmc/caolis/windows/internal/app/queue"
	"github.com/nanodevmc/caolis/windows/internal/app/storage"
	"github.com/nanodevmc/caolis/windows/internal/app/tracksearch"
)

type lyricLookup interface {
	Lookup(context.Context, lyrics.Query) (*lyrics.Record, error)
}

// Audio analysis is useful in the background and must not compete with playback.
var audioAnalysisSlot = make(chan struct{}, 1)

// model is mutated only on the UI thread. Workers return through post.
type Model struct {
	Root                                                string
	Settings                                            *preferences.Store
	Stats                                               *listening.Store
	listen                                              listening.Session
	StatsWriter, SettingsWriter                         *storage.SerialWriter
	Closing                                             bool
	Local                                               *library.Catalog
	Remote                                              *online.Catalog
	lyricProvider                                       lyricLookup
	Queue                                               *player.Queue
	prefetch                                            *trackPrefetch
	Sessions                                            *player.SessionStore
	SessionWriter                                       *storage.SessionWriter
	Audio                                               *AudioOutput
	Post                                                func(func())
	Changed                                             func()
	Page, PreviousPage, Query, Notice                   string
	History                                             []string
	PageScroll                                          map[string]int
	Results, Tracks, ArtistTracks                       []domain.Track
	searchDiagnostics                                   map[string]searchDiagnostic
	Explanation                                         []string
	searchIndex                                         []tracksearch.Entry
	searchRevision                                      uint64
	SearchIndexPending                                  bool
	searchResultsRevision                               uint64
	searchRankKey                                       searchRankKey
	searchRanked                                        []domain.Track
	SearchRankPending                                   bool
	rankKey                                             recommendationKey
	rankedTracks                                        []domain.Track
	rankedAt                                            time.Time
	RankPending                                         bool
	discovered                                          []domain.Track
	DiscoveryCancel                                     context.CancelFunc
	discoveryAt                                         time.Time
	discoveryRevision                                   uint64
	waveRankKey                                         recommendationKey
	WaveArtists                                         []string
	discoveryKey                                        string
	discoveryID                                         uint64
	Artist                                              string
	AutoPlayArtist                                      string
	ArtistInfo                                          *online.ArtistInfo
	ActiveTrack                                         domain.Track
	HasActive                                           bool
	Lyric                                               *lyrics.Record
	LyricLines                                          []lyrictext.Line
	LyricTrack                                          domain.Track
	LyricLoading, Searching, Loading, Scanning, Wave    bool
	LyricFollow                                         bool
	ArtistLoading, ArtistInfoLoading                    bool
	Position, Duration                                  float64
	Levels                                              [64]float64
	Scroll                                              int
	SearchCancel, LoadCancel, ArtistCancel, LyricCancel context.CancelFunc
	unknownCancel                                       context.CancelFunc
	ScanCancel                                          context.CancelFunc
	loadID, searchID, artistID, LyricID, scanID         int
	restored                                            player.Session
	failedTracks                                        map[string]bool
	savedPending                                        map[string]bool
}

func NewModel(root string, post func(func()), changed func()) (*Model, error) {
	if err := os.MkdirAll(root, 0700); err != nil {
		return nil, err
	}
	settings, err := preferences.Open(filepath.Join(root, "settings.json"))
	if err != nil {
		return nil, err
	}
	// Adopt the new Windows studio palette once. Explicit non-default themes
	// remain unchanged, and choosing Lime later is respected.
	if settings.Snapshot().WindowsThemeRevision < 1 {
		if err := settings.Update(func(s *preferences.Settings) {
			if s.Theme == "dark-lime" {
				s.Theme = "dark-ink"
			}
			s.WindowsThemeRevision = 1
		}); err != nil {
			return nil, err
		}
	}
	if settings.Snapshot().WindowsTrayRevision < 1 {
		if err := settings.Update(func(s *preferences.Settings) {
			// Restore close-to-tray once for installations with the old
			// setting disabled. Subsequent choices remain untouched.
			s.HideToTrayOnClose = true
			s.WindowsTrayRevision = 1
		}); err != nil {
			return nil, err
		}
	}
	stats, err := listening.Open(filepath.Join(root, "listening.json"))
	if err != nil {
		return nil, err
	}
	m := &Model{Root: root, Settings: settings, Stats: stats, Local: library.NewCatalog(), Remote: online.NewCatalog(), lyricProvider: lyrics.NewProvider(), Queue: player.NewQueue(), Sessions: player.NewSessionStore(filepath.Join(root, "session.json")), Post: post, Changed: changed, Page: "home", PageScroll: make(map[string]int)}
	m.SessionWriter = storage.NewSessionWriter(m.Sessions)
	m.StatsWriter = storage.NewSerialWriter(post)
	m.SettingsWriter = storage.NewSerialWriter(post)
	_ = m.Queue.SetVolume(settings.Snapshot().Volume)
	m.restored, _ = m.Sessions.Load()
	return m, nil
}

func (m *Model) Scan() {
	if m.ScanCancel != nil {
		m.ScanCancel()
	}
	m.scanID++
	id := m.scanID
	ctx, cancel := context.WithCancel(context.Background())
	m.ScanCancel = cancel
	folders := append([]string(nil), m.Settings.SnapshotPreferences().MusicFolders...)
	m.Scanning = len(folders) > 0
	m.Changed()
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
		m.Post(func() {
			if id != m.scanID || ctx.Err() != nil {
				return
			}
			cancel()
			m.ScanCancel = nil
			for _, folder := range scanned {
				m.Local.ForgetRoot(folder)
			}
			m.Local.Upsert(found)
			m.Local.Upsert(m.Settings.Snapshot().SavedOnlineTracks)
			m.applyLikes()
			m.Scanning = false
			if len(m.restored.State.Queue) > 0 {
				m.restored.State = queue.ResolveSessionQueue(m.restored.State, m.Local.Get)
				m.Local.Upsert(m.restored.State.Queue)
				if m.Queue.Restore(m.restored.State) == nil {
					state := m.Queue.Snapshot()
					if state.CurrentIndex >= 0 && state.CurrentIndex < len(state.Queue) {
						m.ActiveTrack, m.HasActive = state.Queue[state.CurrentIndex], true
					}
					m.Position = state.Position
					m.Wave = m.restored.Wave
					m.WaveArtists = m.restored.WaveArtists
					if t, ok := m.Current(); ok {
						m.Duration = float64(t.DurationSeconds)
					}
				}
				m.restored = player.Session{}
			}
			m.RefreshTracks()
			m.Changed()
		})
	}()
}

func (m *Model) applyLikes() {
	liked := map[string]bool{}
	for _, id := range m.Settings.SnapshotPreferences().LikedTrackIDs {
		liked[id] = true
	}
	m.Local.SetLikedIDs(liked)
}

func (m *Model) Current() (domain.Track, bool) {
	t := m.ActiveTrack
	if m.HasActive && m.Stats != nil {
		t.Disliked = m.Stats.IsDisliked(t.ID)
	}
	return t, m.HasActive
}

func (m *Model) GoPage(page string) {
	m.CancelUnknown()
	// Navigation from the visible page behind the lyrics drawer should
	// preserve that page as the history entry.
	if m.Page == "lyrics" && page != "back" && page != "lyrics" {
		base := m.PreviousPage
		if base == "" || base == "lyrics" {
			base = "home"
		}
		if n := len(m.History); n > 0 && m.History[n-1] == base {
			m.History = m.History[:n-1]
		}
		m.PageScroll["lyrics"] = m.Scroll
		m.Page, m.Scroll = base, m.PageScroll[base]
	}
	if page == "back" {
		page = "home"
		if n := len(m.History); n > 0 {
			page = m.History[n-1]
			m.History = m.History[:n-1]
		}
	} else if page != m.Page {
		m.pushHistory(m.Page)
	}
	if page != m.Page {
		m.PageScroll[m.Page] = m.Scroll
		m.PreviousPage = m.Page
		m.Page = page
		m.Scroll = m.PageScroll[page]
	}
	if page == "lyrics" && m.HasActive {
		// A track may have changed while the lyrics page was in history.
		m.followLyricsFor(m.ActiveTrack, false)
	}
	m.Notice = ""
	m.RefreshTracks()
	if page == "wave" {
		m.discoverRecommendations()
	}
	m.Changed()
}

// Keep navigation useful during long listening sessions without growing forever.
func (m *Model) pushHistory(page string) {
	const limit = 64
	if len(m.History) == limit {
		copy(m.History, m.History[1:])
		m.History[limit-1] = page
		return
	}
	m.History = append(m.History, page)
}

func (m *Model) RefreshTracks() {
	// These pages do not draw a track list. Keep the underlying list for back
	// navigation without copying or sorting the whole library on every update.
	switch m.Page {
	case "lyrics", "full", "settings", "themes", "languages", "quick-actions", "outputs", "profile", "qr", "statistics", "diagnostics", "why":
		return
	}
	if m.Page == "home" || m.Page == "wave" {
		m.refreshRecommendations()
		return
	}
	var disliked map[string]bool
	if m.Stats != nil {
		disliked = m.Stats.DislikedIDs()
	}
	markDislikes := func(tracks []domain.Track) {
		for i := range tracks {
			tracks[i].Disliked = disliked[tracks[i].ID]
		}
	}
	if m.Page == "search" {
		m.Tracks = m.searchTracks()
		markDislikes(m.Tracks)
		liked := make(map[string]bool)
		for _, id := range m.Settings.SnapshotPreferences().LikedTrackIDs {
			liked[id] = true
		}
		for i := range m.Tracks {
			m.Tracks[i].Liked = liked[m.Tracks[i].ID]
		}
		return
	}
	switch m.Page {
	case "queue":
		m.Tracks = m.Queue.Snapshot().Queue
		markDislikes(m.Tracks)
		liked := make(map[string]bool)
		for _, id := range m.Settings.SnapshotPreferences().LikedTrackIDs {
			liked[id] = true
		}
		for i := range m.Tracks {
			m.Tracks[i].Liked = liked[m.Tracks[i].ID]
		}
		return
	case "artist":
		m.Tracks = append([]domain.Track(nil), m.ArtistTracks...)
		markDislikes(m.Tracks)
		return
	}
	all := m.Local.All()
	markDislikes(all)
	cfg := m.Settings.SnapshotPreferences()
	liked := make(map[string]bool, len(cfg.LikedTrackIDs))
	for _, id := range cfg.LikedTrackIDs {
		liked[id] = true
	}
	for i := range all {
		all[i].Liked = liked[all[i].ID]
	}
	switch m.Page {
	case "liked":
		m.Tracks = nil
		for _, t := range all {
			if t.Liked {
				m.Tracks = append(m.Tracks, t)
			}
		}
	default:
		m.Tracks = all
	}
	markDislikes(m.Tracks)
}

func Contains(values []string, value string) bool {
	for _, v := range values {
		if v == value {
			return true
		}
	}
	return false
}
func (m *Model) Search(q string) {
	m.CancelUnknown()
	m.Query = q
	m.Results = nil
	m.searchResultsRevision++
	m.Scroll = 0
	m.searchID++
	m.searchDiagnostics = make(map[string]searchDiagnostic)
	id := m.searchID
	if m.SearchCancel != nil {
		m.SearchCancel()
	}
	if m.Page != "search" {
		m.pushHistory(m.Page)
		m.Page = "search"
	}
	m.RefreshTracks()
	m.Searching = len([]rune(strings.TrimSpace(q))) >= 2
	m.Changed()
	if len([]rune(strings.TrimSpace(q))) < 2 {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	m.SearchCancel = cancel
	filters := searchquery.Parse(q)
	if !filters.Valid() {
		m.Searching = false
		return
	}
	m.Searching = true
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
		matcher := tracksearch.NewMatcher(q)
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
			m.Results = nil
			m.searchResultsRevision++
			scores := make(map[string]int)
			for _, part := range parts {
				for _, track := range part {
					if _, seen := scores[track.ID]; seen {
						continue
					}
					if score := matcher.Score(track); score > 0 {
						scores[track.ID] = score
						m.Results = append(m.Results, track)
					}
				}
			}
			sort.SliceStable(m.Results, func(i, j int) bool { return scores[m.Results[i].ID] > scores[m.Results[j].ID] })
			m.Searching = remaining > 0
			// Results remain available when returning to search. Avoid rebuilding
			// unrelated pages while a background source finishes.
			if m.Page == "search" || m.Page == "diagnostics" {
				if failures == len(sources) {
					m.Notice = localize.Translate("searchFailed", m.Settings.SnapshotPreferences().Language)
				}
				m.RefreshTracks()
				m.Changed()
			}
		}
		for i, source := range sources {
			go func(i int, source string) {
				if source == "zaycev" && (filters.HasAuthor || (!filters.HasSong && filters.Text != "")) {
					batch := batch.New(m.Post, func(page []domain.Track) { apply(i, page, false, nil) })
					artist := filters.Text
					if filters.HasAuthor {
						artist = filters.Author
					}
					tracks, found, err := m.Remote.SearchZaycevArtistPages(ctx, artist, batch.Add)
					batch.Finish(ctx.Err() == nil)
					if found {
						tracks = nil // artist pages were already published
					}
					// SearchSource uses this same provider. Retrying it here would
					// double the delay whenever the provider is unavailable.
					m.Post(func() { apply(i, tracks, true, err) })
					return
				}
				tracks, err := m.Remote.SearchSource(ctx, filters.RemoteText(), source)
				m.Post(func() { apply(i, tracks, true, err) })
			}(i, source)
		}
	}()
}

func (m *Model) AddFolder(folder string) {
	if folder == "" {
		return
	}
	origin := m.Page
	m.WriteSetting(func(s *preferences.Settings) {
		if !Contains(s.MusicFolders, folder) {
			s.MusicFolders = append(s.MusicFolders, folder)
		}
	}, func(err error) {
		if err != nil {
			m.Fail(err)
			return
		}
		m.Scan()
		if m.Page == origin {
			m.GoPage("library")
		}
	})
}

func (m *Model) Fail(err error) {
	if err != nil {
		log.Printf("operation failed: %v", err)
		m.Notice = localize.Translate("operationFailed", m.Settings.SnapshotPreferences().Language)
		m.Changed()
	}
}

func (m *Model) Like(t domain.Track) {
	var liked bool
	m.WriteSetting(func(s *preferences.Settings) {
		liked = !Contains(s.LikedTrackIDs, t.ID)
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
			if liked || m.Stats.Stats(t.ID).PlayCount > 0 {
				t.Liked = liked
				saved = append(saved, t)
			}
			s.SavedOnlineTracks = saved
		}
	}, func(err error) {
		if err != nil {
			m.Fail(err)
			return
		}
		t.Liked = liked
		if m.HasActive && m.ActiveTrack.ID == t.ID {
			m.ActiveTrack.Liked = liked
		}
		m.Local.Upsert([]domain.Track{t})
		m.RefreshTracks()
		m.Changed()
	})
}

// Settings may contain a large feature library. Serialize UI writes in the
// background while applying their completion on the UI thread.
func (m *Model) WriteSetting(change func(*preferences.Settings), done func(error)) {
	if m.Closing {
		return
	}
	complete := func(err error) {
		if !m.Closing && done != nil {
			done(err)
		}
	}
	write := func() error { return m.Settings.Update(change) }
	if m.SettingsWriter != nil {
		m.SettingsWriter.Submit(write, complete)
	} else {
		complete(write())
	}
}

func (m *Model) Dislike(t domain.Track) {
	m.writeStats(func() error { return m.Stats.ToggleDisliked(t) }, func(err error) {
		if err != nil {
			m.Fail(err)
			return
		}
		if m.Stats.IsDisliked(t.ID) {
			wasCurrent := m.HasActive && m.ActiveTrack.ID == t.ID
			wasPlaying := m.Queue.Status().IsPlaying
			upcoming := m.Queue.Upcoming(1)
			next, changed := m.Queue.Remove(t.ID)
			if wasCurrent && changed {
				if len(upcoming) > 0 && next.ID != "" {
					m.Start(next, 0, wasPlaying)
				} else {
					if m.LoadCancel != nil {
						m.LoadCancel()
					}
					m.loadID++
					m.finishPlayback()
					m.HasActive = false
					m.ActiveTrack = domain.Track{}
					m.Duration = 0
				}
			} else {
				m.RefreshPrefetch()
				m.Save()
			}
		}
		m.RefreshTracks()
		m.Changed()
	})
}

func (m *Model) writeStats(write func() error, done func(error)) {
	if m.Closing {
		return
	}
	complete := func(err error) {
		if !m.Closing && done != nil {
			done(err)
		}
	}
	if m.StatsWriter != nil {
		m.StatsWriter.Submit(write, complete)
	} else {
		complete(write())
	}
}

func (m *Model) Play(t domain.Track, list []domain.Track) {
	m.PlayAt(t, list, 0)
}

func (m *Model) PlayAt(t domain.Track, list []domain.Track, position float64) {
	m.CancelUnknown()
	previous, hadPrevious := m.Current()
	if m.Stats != nil && m.Stats.IsDisliked(t.ID) {
		return
	}
	if m.Stats != nil {
		filtered := make([]domain.Track, 0, len(list))
		for _, item := range list {
			if !m.Stats.IsDisliked(item.ID) {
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
	if err := m.Queue.Replace(list, t.ID); err != nil {
		m.Fail(err)
		return
	}
	if hadPrevious && previous.ID != t.ID {
		m.recordEarlySkip(previous)
	}
	m.Start(t, position, true)
}

func (m *Model) Start(t domain.Track, pos float64, play bool) {
	if m.Stats != nil && m.Stats.IsDisliked(t.ID) {
		if next, ok := m.Queue.SkipFailed(m.Stats.DislikedIDs()); ok {
			if !play && m.Queue.Status().IsPlaying {
				m.Queue.TogglePlayback()
			}
			m.Start(next, 0, play)
			return
		}
		if m.LoadCancel != nil {
			m.LoadCancel()
		}
		m.loadID++
		m.HasActive = false
		m.ActiveTrack = domain.Track{}
		m.finishPlayback()
		return
	}
	trackChanged := !m.HasActive || m.ActiveTrack.ID != t.ID
	m.listen.SetPlaying(false, time.Now())
	if trackChanged {
		m.listen.Reset()
	}
	if m.Stats != nil {
		t.Disliked = m.Stats.IsDisliked(t.ID)
	}
	m.ActiveTrack, m.HasActive = t, true
	if trackChanged && m.Wave {
		if len(m.WaveArtists) == 0 {
			var plays map[string]int
			if m.Stats != nil {
				plays = m.ProfileSignals(m.Settings.SnapshotPreferences()).ArtistPlays
			}
			m.WaveArtists = recommend.WaveArtistSeeds(t, m.rankedTracks, plays, 5)
		}
		m.refreshRecommendations()
		m.discoverRecommendations()
	} else if !m.Wave {
		m.WaveArtists = nil
	}
	if m.LoadCancel != nil {
		m.LoadCancel()
	}
	m.loadID++
	id := m.loadID
	if m.Audio != nil {
		m.Audio.stop()
	}
	m.Position = pos
	// Streaming seeks reopen the source; persist the requested position before
	// the asynchronous load completes.
	m.Queue.SetPosition(t.ID, pos)
	m.Duration = float64(t.DurationSeconds)
	m.followLyricsFor(t, trackChanged)
	m.Levels = [64]float64{}
	m.Loading = true
	m.Notice = ""
	m.Save()
	m.Changed()
	ctx, cancel := context.WithCancel(context.Background())
	m.LoadCancel = cancel
	var prepared *prefetchJob
	if m.prefetch != nil {
		prepared = m.prefetch.claim(t.ID)
		if prepared != nil && pos != 0 {
			prepared.discard()
			prepared = nil
		}
		if m.Queue.Status().IsPlaying {
			m.prefetch.retain(m.Queue.Upcoming(player.PrefetchTrackCount))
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
		m.Post(func() {
			if id != m.loadID || ctx.Err() != nil {
				if source != nil {
					_ = source.decoder.Close()
				}
				return
			}
			m.Loading = false
			if err != nil {
				m.handlePlaybackFailure(t, err, play)
				return
			}
			if m.Audio == nil {
				source.decoder.Close()
				m.PauseAfterFailure()
				m.Fail(errors.New("audio output unavailable"))
				return
			}
			cfg := m.Settings.SnapshotPreferences()
			if err = m.Audio.start(source, pos, cfg.Volume, play); err != nil {
				m.PauseAfterFailure()
				m.Fail(err)
				return
			}
			m.listen.Start(t.ID, play, time.Now())
			m.RefreshPrefetch()
			if play {
				at := time.Now()
				m.writeStats(func() error { return m.Stats.RecordPlay(t, at) }, func(err error) {
					if err != nil {
						log.Printf("record listening: %v", err)
						return
					}
					m.RefreshTracks()
					m.Changed()
				})
				if t.Path == "" && t.StreamURL != "" {
					m.rememberOnline(t)
				}
			}
			m.RefreshTracks()
			m.Changed()
		})
	}()
}

func (m *Model) RefreshPrefetch() {
	if !m.Queue.Status().IsPlaying || m.Closing {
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
	m.prefetch.update(m.Queue.Upcoming(player.PrefetchTrackCount))
}

func (m *Model) handlePlaybackFailure(t domain.Track, err error, tryNext bool) {
	log.Printf("playback failed for track %q: %s", t.ID, playbackFailureReason(err))
	if tryNext {
		if m.failedTracks == nil {
			m.failedTracks = make(map[string]bool)
		}
		m.failedTracks[t.ID] = true
		if next, ok := m.Queue.SkipFailed(m.failedTracks); ok {
			m.Start(next, 0, true)
			return
		}
	}
	if m.Audio != nil {
		m.Audio.stop()
	}
	m.PauseAfterFailure()
	m.Fail(err)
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

func (m *Model) PauseAfterFailure() {
	if m.Queue.Status().IsPlaying {
		m.Queue.TogglePlayback()
	}
	m.RefreshPrefetch()
	m.Save()
}

// Replaying after the queue ends should start at zero, even when autoplay is off.
func (m *Model) finishPlayback() {
	m.listen.Reset()
	if m.Audio != nil {
		m.Audio.stop()
	}
	if m.Queue.Status().IsPlaying {
		m.Queue.TogglePlayback()
	}
	m.RefreshPrefetch()
	if t, ok := m.Current(); ok {
		m.Queue.SetPosition(t.ID, 0)
	}
	m.Position = 0
	m.Levels = [64]float64{}
	m.Loading = false
	m.Save()
	m.Changed()
}

func (m *Model) rememberOnline(t domain.Track) {
	m.Local.Upsert([]domain.Track{t})
	if m.Settings.HasSavedOnlineTrack(t.ID) || m.savedPending[t.ID] {
		return
	}
	if m.savedPending == nil {
		m.savedPending = make(map[string]bool)
	}
	m.savedPending[t.ID] = true
	m.WriteSetting(func(s *preferences.Settings) {
		for _, saved := range s.SavedOnlineTracks {
			if saved.ID == t.ID {
				return
			}
		}
		s.SavedOnlineTracks = append(s.SavedOnlineTracks, t)
	}, func(err error) {
		delete(m.savedPending, t.ID)
		if err != nil {
			m.Fail(err)
		}
	})
}

func (m *Model) Toggle() {
	m.CancelUnknown()
	if m.Loading {
		return
	}
	t, ok := m.Current()
	if !ok {
		return
	}
	if m.Audio == nil || m.Audio.Source == nil {
		if !m.Queue.Status().IsPlaying {
			m.Queue.TogglePlayback()
		}
		m.Start(t, m.Position, true)
		return
	}
	m.Audio.toggle()
	playing := m.Queue.TogglePlayback()
	m.listen.SetPlaying(playing, time.Now())
	m.RefreshPrefetch()
	m.Save()
	m.Changed()
}

func (m *Model) Step(previous bool) {
	m.CancelUnknown()
	m.step(previous, true)
}

func (m *Model) step(previous, manual bool) {
	old, hadOld := m.Current()
	if m.Loading && m.LoadCancel != nil {
		m.LoadCancel()
	}
	var t domain.Track
	var err error
	if previous {
		t, err = m.Queue.Previous()
	} else {
		t, err = m.Queue.Next()
	}
	if err != nil {
		return
	}
	if !m.Queue.Status().IsPlaying {
		m.finishPlayback()
		return
	}
	if manual && hadOld && old.ID != t.ID {
		m.recordEarlySkip(old)
	}
	m.listen.Reset()
	m.Start(t, 0, true)
}

func (m *Model) Tick() {
	if m.Audio == nil || m.Audio.Source == nil {
		return
	}
	pos, dur, done, levels := m.Audio.status()
	m.Position = pos
	m.Duration = dur
	m.Levels = levels
	if t, ok := m.Current(); ok {
		// A track that plays successfully for a while starts a new recovery cycle.
		if pos >= 10 {
			m.failedTracks = nil
		}
		if samples := m.Audio.Source.takeSamples(); len(samples) >= 2048 {
			m.analyse(t.ID, samples)
		}
		_ = m.Queue.SetPosition(t.ID, pos)
	}
	if done {
		if err := m.Audio.takeFailure(); err != nil {
			if t, ok := m.Current(); ok {
				m.handlePlaybackFailure(t, err, true)
				return
			}
		}
		if !m.Settings.SnapshotPreferences().Autoplay && !m.Wave {
			m.finishPlayback()
			return
		}
		m.step(false, false)
		return
	}
}

func (m *Model) analyse(id string, samples []float32) {
	if m.Settings.HasTrackFeatures(id, audiofeatures.FeatureCount) {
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
		if err := m.Settings.Update(func(s *preferences.Settings) {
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

func (m *Model) Seek(fraction float64) {
	if m.Audio == nil || m.Duration <= 0 {
		return
	}
	fraction = max(0, min(1, fraction))
	pos := fraction * m.Duration
	if pos >= m.Duration*0.9 && pos-m.Position >= 10 {
		if t, ok := m.Current(); ok {
			m.recordEarlySkip(t)
		}
	}
	if m.Audio.Source != nil && m.Audio.Source.network != nil {
		t, ok := m.Current()
		if ok {
			m.Start(t, pos, m.Queue.Status().IsPlaying)
		}
		return
	}
	if err := m.Audio.seek(pos); err != nil {
		m.Fail(err)
		return
	}
	m.Position = pos
	if t, ok := m.Current(); ok {
		_ = m.Queue.SetPosition(t.ID, pos)
	}
	m.Save()
	m.Changed()
}

func (m *Model) Save() {
	session := player.Session{State: m.Queue.Snapshot(), Wave: m.Wave, WaveArtists: m.WaveArtists}
	if m.SessionWriter != nil {
		m.SessionWriter.Save(session)
	} else if err := m.Sessions.Save(session); err != nil {
		log.Printf("save playback session: %v", err)
	}
}

func (m *Model) SavePosition(id string, position float64) {
	if m.SessionWriter != nil {
		m.SessionWriter.Position(id, position)
	} else if err := m.Sessions.SavePosition(id, position); err != nil {
		log.Printf("save playback position: %v", err)
	}
}

func (m *Model) SetVolume(v float64) {
	v = max(0, min(1, v))
	_ = m.Queue.SetVolume(v)
	if m.Audio != nil {
		m.Audio.setVolume(v)
	}
}

func (m *Model) SaveVolume() {
	v := m.Queue.Status().Volume
	m.WriteSetting(func(s *preferences.Settings) { s.Volume = v }, func(err error) {
		if err != nil {
			m.Fail(err)
		}
	})
}

func (m *Model) OpenLyrics() {
	t, ok := m.Current()
	if !ok {
		return
	}
	m.OpenLyricsFor(t)
}

func (m *Model) OpenLyricsFor(t domain.Track) {
	current, ok := m.Current()
	m.LyricFollow = ok && t.ID != "" && current.ID == t.ID
	if m.Page == "lyrics" {
		m.Scroll = 0
	}
	m.requestLyrics(t)
	m.GoPage("lyrics")
}

func (m *Model) followLyricsFor(t domain.Track, trackChanged bool) {
	if m.Page == "lyrics" && trackChanged {
		m.LyricFollow = true
	}
	if m.Page == "lyrics" && m.LyricFollow && t.ID != "" && m.LyricTrack.ID != t.ID {
		m.requestLyrics(t)
		m.Scroll = 0
	}
}

// Replacing a request invalidates its result even if the provider ignores
// cancellation. Track changes must never publish the previous song's text.
func (m *Model) requestLyrics(t domain.Track) {
	if m.LyricCancel != nil {
		m.LyricCancel()
	}
	m.Lyric = nil
	m.LyricLines = nil
	m.LyricTrack = t
	m.PageScroll["lyrics"] = 0
	m.LyricLoading = true
	m.LyricID++
	id := m.LyricID
	ctx, cancel := context.WithCancel(context.Background())
	m.LyricCancel = cancel
	duration := t.DurationSeconds
	if t.ID == m.Queue.Status().CurrentID && m.Duration > 0 {
		duration = int(m.Duration)
	}
	go func() {
		r, err := m.lyricProvider.Lookup(ctx, lyrics.Query{Title: t.Title, Artist: t.Artist, Album: t.Album, Duration: duration})
		m.Post(func() {
			if id != m.LyricID || ctx.Err() != nil {
				return
			}
			m.Lyric = r
			m.LyricLines = lyrictext.Parse(r)
			m.LyricLoading = false
			if err != nil {
				log.Printf("lyrics lookup: %v", err)
			}
			m.Changed()
		})
	}()
}

func (m *Model) OpenArtist(name string) {
	name = strings.TrimSpace(name)
	if name == "" {
		return
	}
	if m.ArtistCancel != nil {
		m.ArtistCancel()
	}
	m.Artist = name
	m.ArtistInfo = nil
	m.ArtistInfoLoading = true
	m.ArtistTracks = nil
	add := func(tracks []domain.Track) {
		m.ArtistTracks = tracksearch.MergeArtists(m.ArtistTracks, tracks, name)
	}
	add(m.Tracks)
	add(m.Results)
	add(m.Local.All())
	m.ArtistLoading = true
	m.artistID++
	id := m.artistID
	m.PageScroll["artist"] = 0
	if m.Page == "artist" {
		m.Scroll = 0
	}
	m.GoPage("artist")
	ctx, cancel := context.WithCancel(context.Background())
	m.ArtistCancel = cancel
	lang := m.Settings.SnapshotPreferences().Language
	go func() {
		info, _ := m.Remote.LookupArtist(ctx, name, lang)
		m.Post(func() {
			if id != m.artistID || ctx.Err() != nil {
				return
			}
			m.ArtistInfo = info
			m.ArtistInfoLoading = false
			if m.Page == "artist" {
				m.Changed()
			}
		})
	}()
	sources := []string{"zaycev", "audius", "archive", "commons"}
	remaining := len(sources) // Updated on the UI thread through post.
	for _, source := range sources {
		go func(source string) {
			var tracks []domain.Track
			if source == "zaycev" {
				batch := batch.New(m.Post, func(page []domain.Track) {
					if id == m.artistID && ctx.Err() == nil {
						add(page)
						m.RefreshArtistPage()
					}
				})
				result, found, _ := m.Remote.SearchZaycevArtistPages(ctx, name, batch.Add)
				batch.Finish(ctx.Err() == nil)
				if !found {
					tracks = result
				}
			} else {
				tracks, _ = m.Remote.SearchSource(ctx, name, source)
			}
			m.Post(func() {
				if id != m.artistID || ctx.Err() != nil {
					return
				}
				add(tracks)
				remaining--
				m.ArtistLoading = remaining > 0
				m.RefreshArtistPage()
			})
		}(source)
	}
}

// Keep background artist results available for back navigation without
// rebuilding the currently visible page for every provider response.
func (m *Model) RefreshArtistPage() {
	if !m.ArtistLoading && m.AutoPlayArtist != "" {
		name := m.AutoPlayArtist
		m.AutoPlayArtist = ""
		if strings.EqualFold(name, m.Artist) {
			m.PlayArtistTracks()
		}
	}
	if m.Page == "artist" {
		m.RefreshTracks()
		m.Changed()
	}
}

func (m *Model) PlayArtistTracks() {
	var tracks []domain.Track
	for _, t := range m.ArtistTracks {
		if !t.Preview && (t.Path != "" || t.StreamURL != "") {
			tracks = append(tracks, t)
		}
	}
	if len(tracks) == 0 {
		log.Printf("no playable full tracks found for artist %q", m.Artist)
		return
	}
	m.Wave = false
	m.Queue.SetOptions(false, false)
	m.Play(tracks[0], tracks)
}

func (m *Model) ExportProfile(done func(profile.EncryptedQR, error)) {
	cfg := m.Settings.SnapshotPreferences()
	s := m.ProfileSignals(cfg)
	artists, genres := m.profilePreferences(cfg)
	go func() {
		b := profile.Bundle{ProfileName: profile.LimitName(cfg.ProfileName), ArtistRatings: cfg.ArtistRatings, PreferredArtists: preferenceKeys(artists), PreferredGenres: preferenceKeys(genres), ArtistPlays: s.ArtistPlays, GenrePlays: s.GenrePlays, LanguagePlays: s.LanguagePlays, AudioFeatures: cfg.AudioProfile}
		raw, err := b.Marshal()
		var qr profile.EncryptedQR
		if err == nil {
			qr, err = profile.EncryptPortableQR(raw)
		}
		m.Post(func() { done(qr, err) })
	}()
}

// Keep imported preferences when re-exporting a profile, and include local likes.
func (m *Model) profilePreferences(cfg preferences.Settings) (map[string]bool, map[string]bool) {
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
		if track, ok := m.Local.Get(id); ok {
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
func (m *Model) ProfileSignals(cfg preferences.Settings) listening.Signals {
	s := m.Stats.Signals(time.Now())
	var imported profile.Bundle
	if cfg.ImportedProfile == "" || json.Unmarshal([]byte(cfg.ImportedProfile), &imported) != nil || imported.Schema != profile.Schema {
		return s
	}
	s.ArtistPlays = MergeCounts(s.ArtistPlays, imported.ArtistPlays)
	s.GenrePlays = MergeCounts(s.GenrePlays, imported.GenrePlays)
	s.LanguagePlays = mergeLanguageCounts(s.LanguagePlays, imported.LanguagePlays)
	return s
}

func MergeCounts(a, b map[string]int) map[string]int {
	out := make(map[string]int, len(a)+len(b))
	for _, counts := range []map[string]int{a, b} {
		for key, count := range counts {
			key = tracksearch.Normalize(key)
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

func LanguageStats(counts map[string]int, lang string) []string {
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

func ProfileStats(counts map[string]int) []string {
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

func (m *Model) ImportProfile(payload, code string, done func(error)) {
	go func() {
		raw, err := profile.DecryptQR(strings.TrimSpace(payload), strings.TrimSpace(code))
		var b profile.Bundle
		if err == nil {
			err = json.Unmarshal([]byte(raw), &b)
		}
		if err == nil {
			err = m.Settings.Update(func(s *preferences.Settings) {
				s.ProfileName = b.ProfileName
				s.ArtistRatings = b.ArtistRatings
				s.AudioProfile = append([]float32(nil), b.AudioFeatures...)
				s.AudioProfileSamples = 0
				if len(s.AudioProfile) == audiofeatures.FeatureCount {
					s.AudioProfileSamples = 1
				}
				s.ImportedProfile = raw
			})
		}
		m.Post(func() { done(err) })
	}()
}
