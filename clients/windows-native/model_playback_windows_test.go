//go:build windows

package main

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/internal/player"
	"github.com/nanodevmc/caolis/internal/preferences"
)

func playbackModel(t *testing.T) *model {
	t.Helper()
	root := t.TempDir()
	settings, err := preferences.Open(filepath.Join(root, "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := settings.Update(func(s *preferences.Settings) { s.Autoplay = false }); err != nil {
		t.Fatal(err)
	}
	track := domain.Track{ID: "track", DurationSeconds: 4}
	queue := player.NewQueue()
	if err := queue.Replace([]domain.Track{track}, track.ID); err != nil {
		t.Fatal(err)
	}
	queue.SetPosition(track.ID, 3)
	return &model{settings: settings, queue: queue, sessions: player.NewSessionStore(filepath.Join(root, "session.json")), activeTrack: track, hasActive: true, position: 3, duration: 4, changed: func() {}}
}

func TestPlaybackEndsAtStartWithoutAutoplay(t *testing.T) {
	m := playbackModel(t)
	source, err := openPCM(testWav(t, sampleRate))
	if err != nil {
		t.Fatal(err)
	}
	// Simulate the output callback completing; no audio device is opened.
	m.audio = &audioOutput{source: source, playing: true, ended: true, position: sampleRate * bytesPerFrame}
	m.tick()
	state := m.queue.Snapshot()
	if state.IsPlaying || state.Position != 0 || m.position != 0 || m.audio.source != nil {
		t.Fatalf("end state: %+v, position %v", state, m.position)
	}
	saved, err := m.sessions.Load()
	if err != nil || saved.State.Position != 0 || saved.State.IsPlaying {
		t.Fatalf("saved end state: %+v, %v", saved, err)
	}
}

func TestLastQueueItemAndFailedOutput(t *testing.T) {
	m := playbackModel(t)
	m.step(false)
	if s := m.queue.Snapshot(); s.IsPlaying || s.Position != 0 || m.position != 0 {
		t.Fatalf("queue end: %+v, position %v", s, m.position)
	}
	m.queue.TogglePlayback()
	m.queue.SetPosition("track", 2)
	m.pauseAfterFailure()
	if s := m.queue.Snapshot(); s.IsPlaying || s.Position != 2 {
		t.Fatalf("failed output: %+v", s)
	}
}

func TestVolumeDragDoesNotRebuildModel(t *testing.T) {
	m := playbackModel(t)
	m.changed = func() { t.Fatal("volume drag rebuilt the entire view") }
	for _, value := range []float64{-1, 0.25, 0.75, 2} {
		m.setVolume(value)
		if got := m.queue.Snapshot().Volume; got != max(0, min(1, value)) {
			t.Fatalf("volume %v: got %v", value, got)
		}
	}
}

func TestLyricsFollowWrappedRowsWhilePaused(t *testing.T) {
	lines := make([]lyricLine, 40)
	for i := range lines {
		lines[i] = lyricLine{at: float64(i), text: strings.Repeat("long words ", 12)}
	}
	track := domain.Track{ID: "track"}
	m := &model{page: "lyrics", lyricLines: lines, lyricTrack: track, activeTrack: track, hasActive: true, position: 20, lyricID: 1}
	s := buildScene(view{page: "lyrics", lyricLines: lines, lyricFollows: true, position: 20}, 800, 560)
	d := &desktop{m: m, main: &surface{scene: s}}
	if !d.followLyrics(time.Now()) {
		t.Fatal("paused lyrics did not move to the active line")
	}
	visible := max(1, (s.scrollArea.H-12)/34)
	want := min(s.maxScroll, max(0, s.lyricRows[20]-visible/2))
	if m.scroll != want || m.scroll <= 20 {
		t.Fatalf("wrapped position: got %d, want %d", m.scroll, want)
	}
	if d.followLyrics(time.Now()) {
		t.Fatal("unchanged lyric position triggered a repaint")
	}
}

func TestLyricsFollowRetriesWhenSurfaceIsNotReady(t *testing.T) {
	track := domain.Track{ID: "track"}
	lines := []lyricLine{{at: 0, text: "first"}, {at: 10, text: "second"}, {at: 20, text: "third"}}
	m := &model{page: "lyrics", lyricLines: lines, lyricTrack: track, activeTrack: track, hasActive: true, position: 20, lyricID: 2}
	d := &desktop{m: m, main: &surface{}}
	if d.followLyrics(time.Now()) {
		t.Fatal("an uninitialized surface should not scroll")
	}
	d.main.scene = scene{lyricRows: []int{0, 10, 20}, scrollArea: rect{H: 80}, maxScroll: 18}
	if !d.followLyrics(time.Now()) || m.scroll != 18 {
		t.Fatalf("active lyric was not positioned after layout: %d", m.scroll)
	}
}

func TestLikeUpdatesCurrentPlayerAndQueue(t *testing.T) {
	posts := make(chan func(), 4)
	m, err := newModel(t.TempDir(), func(f func()) { posts <- f }, func() {})
	if err != nil {
		t.Fatal(err)
	}
	defer m.settingsWriter.close()
	apply := func() {
		select {
		case f := <-posts:
			f()
		case <-time.After(3 * time.Second):
			t.Fatal("like write did not finish")
		}
	}
	track := domain.Track{ID: "track", Title: "Song", Path: "song.mp3"}
	m.local.Merge([]domain.Track{track})
	if err := m.queue.Replace([]domain.Track{track}, track.ID); err != nil {
		t.Fatal(err)
	}
	m.activeTrack, m.hasActive, m.page = track, true, "full"
	m.like(track)
	apply()
	if current, _ := m.current(); !current.Liked {
		t.Fatal("current player did not reflect the like")
	}
	m.page = "queue"
	m.refreshTracks()
	if len(m.tracks) != 1 || !m.tracks[0].Liked {
		t.Fatal("queue did not reflect the like")
	}
	m.like(track)
	apply()
	if current, _ := m.current(); current.Liked || m.tracks[0].Liked {
		t.Fatal("unlike did not update both views")
	}
}

func TestRapidLikesRemainOrderedWhileSettingsAreBusy(t *testing.T) {
	posts := make(chan func(), 8)
	m, err := newModel(t.TempDir(), func(f func()) { posts <- f }, func() {})
	if err != nil {
		t.Fatal(err)
	}
	defer m.settingsWriter.close()
	track := domain.Track{ID: "track", Title: "Song", Path: "song.mp3"}
	m.local.Merge([]domain.Track{track})
	m.activeTrack, m.hasActive, m.page = track, true, "full"
	started, release, finished := make(chan struct{}), make(chan struct{}), make(chan struct{})
	go func() {
		_ = m.settings.Update(func(*preferences.Settings) { close(started); <-release })
		close(finished)
	}()
	<-started
	// These calls must return while a disk update holds the settings write lock.
	m.like(track)
	m.like(track)
	close(release)
	<-finished
	for i := 0; i < 2; i++ {
		select {
		case f := <-posts:
			f()
		case <-time.After(5 * time.Second):
			t.Fatal("queued like did not complete")
		}
	}
	if current, _ := m.current(); current.Liked || contains(m.settings.SnapshotPreferences().LikedTrackIDs, track.ID) {
		t.Fatal("two likes did not cancel each other")
	}
}

func TestNavigationHistoryRemainsBounded(t *testing.T) {
	m, err := newModel(t.TempDir(), func(func()) {}, func() {})
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 1000; i++ {
		m.goPage("settings")
		m.goPage("themes")
	}
	if len(m.history) > 64 {
		t.Fatalf("history grew to %d entries", len(m.history))
	}
	m.goPage("back")
	if m.page != "settings" {
		t.Fatalf("back returned to %s", m.page)
	}
}

func TestBackgroundArtistResultsDoNotRebuildOtherPages(t *testing.T) {
	visible := domain.Track{ID: "visible"}
	artistTrack := domain.Track{ID: "artist-track"}
	changes := 0
	m := &model{page: "home", tracks: []domain.Track{visible}, artistTracks: []domain.Track{artistTrack}, changed: func() { changes++ }}
	m.refreshArtistPage()
	if changes != 0 || len(m.tracks) != 1 || m.tracks[0].ID != visible.ID {
		t.Fatal("background artist results changed the visible page")
	}
	m.page = "artist"
	m.refreshArtistPage()
	if changes != 1 || len(m.tracks) != 1 || m.tracks[0].ID != artistTrack.ID {
		t.Fatal("artist page did not receive its results")
	}
}

func TestDislikeUpdatesRowsAndFullPlayer(t *testing.T) {
	posts := make(chan func(), 4)
	m, err := newModel(t.TempDir(), func(f func()) { posts <- f }, func() {})
	if err != nil {
		t.Fatal(err)
	}
	defer m.statsWriter.close()
	defer m.sessionWriter.close()
	track := domain.Track{ID: "track", Title: "Song", Path: "song.mp3"}
	m.local.Merge([]domain.Track{track})
	m.activeTrack, m.hasActive, m.page = track, true, "library"
	for _, want := range []bool{true, false} {
		m.dislike(track)
		select {
		case f := <-posts:
			f()
		case <-time.After(3 * time.Second):
			t.Fatal("feedback did not finish")
		}
		current, _ := m.current()
		if current.Disliked != want || len(m.tracks) != 1 || m.tracks[0].Disliked != want {
			t.Fatalf("feedback %v: current=%+v, rows=%+v", want, current, m.tracks)
		}
		for _, page := range []string{"library", "full"} {
			s := buildScene(view{page: page, lang: "en", current: current, hasCurrent: true, tracks: m.tracks}, 1200, 720)
			found := false
			for _, e := range s.items {
				if e.kind == "icon" && e.text == dislikeIcon(want) {
					found = true
				}
			}
			if !found {
				t.Fatalf("%s did not display feedback %v", page, want)
			}
		}
	}
}

func TestReopeningSourceSavesRequestedPosition(t *testing.T) {
	m := playbackModel(t)
	posted := make(chan func(), 1)
	m.post = func(f func()) { posted <- f }
	m.start(m.activeTrack, 2, false)
	defer m.loadCancel()
	if got := m.queue.Snapshot().Position; got != 2 {
		t.Fatalf("queue position: %v", got)
	}
	saved, err := m.sessions.Load()
	if err != nil || saved.State.Position != 2 {
		t.Fatalf("saved position: %+v, %v", saved, err)
	}
	select {
	case <-posted:
	case <-time.After(3 * time.Second):
		t.Fatal("load did not finish")
	}
}
