//go:build windows

package desktop

import testutil "github.com/nanodevmc/caolis/windows/internal/app/testutil"

import (
	lyrictext "github.com/nanodevmc/caolis/windows/internal/app/lyrictext"
	model "github.com/nanodevmc/caolis/windows/internal/app/model"
	ui "github.com/nanodevmc/caolis/windows/internal/app/ui"
)

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/nanodevmc/caolis/core/domain"
	"github.com/nanodevmc/caolis/core/player"
	"github.com/nanodevmc/caolis/core/preferences"
)

func PlaybackModel(t *testing.T) *model.Model {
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
	return &model.Model{Settings: settings, Queue: queue, Sessions: player.NewSessionStore(filepath.Join(root, "session.json")), ActiveTrack: track, HasActive: true, Position: 3, Duration: 4, Changed: func() {}}
}

func TestPlaybackEndsAtStartWithoutAutoplay(t *testing.T) {
	m := PlaybackModel(t)
	source, err := model.OpenPCM(testutil.Wav(t, model.SampleRate, model.SampleRate))
	if err != nil {
		t.Fatal(err)
	}
	// Simulate the output callback completing; no audio device is opened.
	m.Audio = &model.AudioOutput{Source: source, Playing: true, Ended: true, Position: model.SampleRate * model.BytesPerFrame}
	m.Tick()
	state := m.Queue.Snapshot()
	if state.IsPlaying || state.Position != 0 || m.Position != 0 || m.Audio.Source != nil {
		t.Fatalf("end state: %+v, position %v", state, m.Position)
	}
	saved, err := m.Sessions.Load()
	if err != nil || saved.State.Position != 0 || saved.State.IsPlaying {
		t.Fatalf("saved end state: %+v, %v", saved, err)
	}
}

func TestLastQueueItemAndFailedOutput(t *testing.T) {
	m := PlaybackModel(t)
	m.Step(false)
	if s := m.Queue.Snapshot(); s.IsPlaying || s.Position != 0 || m.Position != 0 {
		t.Fatalf("queue end: %+v, position %v", s, m.Position)
	}
	m.Queue.TogglePlayback()
	m.Queue.SetPosition("track", 2)
	m.PauseAfterFailure()
	if s := m.Queue.Snapshot(); s.IsPlaying || s.Position != 2 {
		t.Fatalf("failed output: %+v", s)
	}
}

func TestVolumeDragDoesNotRebuildModel(t *testing.T) {
	m := PlaybackModel(t)
	m.Changed = func() { t.Fatal("volume drag rebuilt the entire view") }
	for _, value := range []float64{-1, 0.25, 0.75, 2} {
		m.SetVolume(value)
		if got := m.Queue.Snapshot().Volume; got != max(0, min(1, value)) {
			t.Fatalf("volume %v: got %v", value, got)
		}
	}
}

func TestLyricsFollowWrappedRowsWhilePaused(t *testing.T) {
	lines := make([]lyrictext.Line, 40)
	for i := range lines {
		lines[i] = lyrictext.Line{At: float64(i), Text: strings.Repeat("long words ", 12)}
	}
	track := domain.Track{ID: "track"}
	m := &model.Model{Page: "lyrics", LyricLines: lines, LyricTrack: track, ActiveTrack: track, HasActive: true, Position: 20, LyricID: 1}
	s := ui.BuildScene(ui.View{Page: "lyrics", LyricLines: lines, LyricFollows: true, Position: 20}, 800, 560)
	d := &desktop{m: m, main: &surface{scene: s}}
	if !d.followLyrics(time.Now()) {
		t.Fatal("paused lyrics did not move to the active line")
	}
	visible := max(1, s.ScrollArea.H/34)
	want := min(s.MaxScroll, max(0, s.LyricRows[20]-visible/2))
	if m.Scroll != want || m.Scroll <= 20 {
		t.Fatalf("wrapped position: got %d, want %d", m.Scroll, want)
	}
	if d.followLyrics(time.Now()) {
		t.Fatal("unchanged lyric position triggered a repaint")
	}
}

func TestLyricsFollowRetriesWhenSurfaceIsNotReady(t *testing.T) {
	track := domain.Track{ID: "track"}
	lines := []lyrictext.Line{{At: 0, Text: "first"}, {At: 10, Text: "second"}, {At: 20, Text: "third"}}
	m := &model.Model{Page: "lyrics", LyricLines: lines, LyricTrack: track, ActiveTrack: track, HasActive: true, Position: 20, LyricID: 2}
	d := &desktop{m: m, main: &surface{}}
	if d.followLyrics(time.Now()) {
		t.Fatal("an uninitialized surface should not scroll")
	}
	d.main.scene = ui.Scene{LyricRows: []int{0, 10, 20}, ScrollArea: ui.Rect{H: 80}, MaxScroll: 18}
	if !d.followLyrics(time.Now()) || m.Scroll != 18 {
		t.Fatalf("active lyric was not positioned after layout: %d", m.Scroll)
	}
}

func TestLikeUpdatesCurrentPlayerAndQueue(t *testing.T) {
	posts := make(chan func(), 4)
	m, err := model.NewModel(t.TempDir(), func(f func()) { posts <- f }, func() {})
	if err != nil {
		t.Fatal(err)
	}
	defer m.SettingsWriter.Close()
	apply := func() {
		select {
		case f := <-posts:
			f()
		case <-time.After(3 * time.Second):
			t.Fatal("like write did not finish")
		}
	}
	track := domain.Track{ID: "track", Title: "Song", Path: "song.mp3"}
	m.Local.Merge([]domain.Track{track})
	if err := m.Queue.Replace([]domain.Track{track}, track.ID); err != nil {
		t.Fatal(err)
	}
	m.ActiveTrack, m.HasActive, m.Page = track, true, "full"
	m.Like(track)
	apply()
	if current, _ := m.Current(); !current.Liked {
		t.Fatal("current player did not reflect the like")
	}
	m.Page = "queue"
	m.RefreshTracks()
	if len(m.Tracks) != 1 || !m.Tracks[0].Liked {
		t.Fatal("queue did not reflect the like")
	}
	m.Like(track)
	apply()
	if current, _ := m.Current(); current.Liked || m.Tracks[0].Liked {
		t.Fatal("unlike did not update both views")
	}
}

func TestRapidLikesRemainOrderedWhileSettingsAreBusy(t *testing.T) {
	posts := make(chan func(), 8)
	m, err := model.NewModel(t.TempDir(), func(f func()) { posts <- f }, func() {})
	if err != nil {
		t.Fatal(err)
	}
	defer m.SettingsWriter.Close()
	track := domain.Track{ID: "track", Title: "Song", Path: "song.mp3"}
	m.Local.Merge([]domain.Track{track})
	m.ActiveTrack, m.HasActive, m.Page = track, true, "full"
	started, release, finished := make(chan struct{}), make(chan struct{}), make(chan struct{})
	go func() {
		_ = m.Settings.Update(func(*preferences.Settings) { close(started); <-release })
		close(finished)
	}()
	<-started
	// These calls must return while a disk update holds the settings write lock.
	m.Like(track)
	m.Like(track)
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
	if current, _ := m.Current(); current.Liked || model.Contains(m.Settings.SnapshotPreferences().LikedTrackIDs, track.ID) {
		t.Fatal("two likes did not cancel each other")
	}
}

func TestNavigationHistoryRemainsBounded(t *testing.T) {
	m, err := model.NewModel(t.TempDir(), func(func()) {}, func() {})
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 1000; i++ {
		m.GoPage("settings")
		m.GoPage("themes")
	}
	if len(m.History) > 64 {
		t.Fatalf("history grew to %d entries", len(m.History))
	}
	m.GoPage("back")
	if m.Page != "settings" {
		t.Fatalf("back returned to %s", m.Page)
	}
}

func TestBackgroundArtistResultsDoNotRebuildOtherPages(t *testing.T) {
	visible := domain.Track{ID: "visible"}
	artistTrack := domain.Track{ID: "artist-track"}
	changes := 0
	m := &model.Model{Page: "home", Tracks: []domain.Track{visible}, ArtistTracks: []domain.Track{artistTrack}, Changed: func() { changes++ }}
	m.RefreshArtistPage()
	if changes != 0 || len(m.Tracks) != 1 || m.Tracks[0].ID != visible.ID {
		t.Fatal("background artist results changed the visible page")
	}
	m.Page = "artist"
	m.RefreshArtistPage()
	if changes != 1 || len(m.Tracks) != 1 || m.Tracks[0].ID != artistTrack.ID {
		t.Fatal("artist page did not receive its results")
	}
}

func TestDislikeUpdatesRowsAndFullPlayer(t *testing.T) {
	posts := make(chan func(), 4)
	m, err := model.NewModel(t.TempDir(), func(f func()) { posts <- f }, func() {})
	if err != nil {
		t.Fatal(err)
	}
	defer m.StatsWriter.Close()
	defer m.SessionWriter.Close()
	track := domain.Track{ID: "track", Title: "Song", Path: "song.mp3"}
	m.Local.Merge([]domain.Track{track})
	m.ActiveTrack, m.HasActive, m.Page = track, true, "library"
	for _, want := range []bool{true, false} {
		m.Dislike(track)
		select {
		case f := <-posts:
			f()
		case <-time.After(3 * time.Second):
			t.Fatal("feedback did not finish")
		}
		current, _ := m.Current()
		if current.Disliked != want || (want && len(m.Tracks) != 0) || (!want && (len(m.Tracks) != 1 || m.Tracks[0].Disliked)) {
			t.Fatalf("feedback %v: current=%+v, rows=%+v", want, current, m.Tracks)
		}
		for _, page := range []string{"library", "full"} {
			if page == "library" && want {
				continue
			}
			s := ui.BuildScene(ui.View{Page: page, Lang: "en", Current: current, HasCurrent: true, Tracks: m.Tracks}, 1200, 720)
			found := false
			for _, e := range s.Items {
				if e.Kind == "icon" && e.Text == ui.DislikeIcon(want) {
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
	m := PlaybackModel(t)
	posted := make(chan func(), 1)
	m.Post = func(f func()) { posted <- f }
	m.Start(m.ActiveTrack, 2, false)
	defer m.LoadCancel()
	if got := m.Queue.Snapshot().Position; got != 2 {
		t.Fatalf("queue position: %v", got)
	}
	saved, err := m.Sessions.Load()
	if err != nil || saved.State.Position != 2 {
		t.Fatalf("saved position: %+v, %v", saved, err)
	}
	select {
	case <-posted:
	case <-time.After(3 * time.Second):
		t.Fatal("load did not finish")
	}
}
