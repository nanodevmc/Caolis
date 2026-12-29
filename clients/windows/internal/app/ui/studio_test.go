package ui

import (
	"fmt"
	"testing"

	"github.com/nanodevmc/caolis/core/domain"
	"github.com/nanodevmc/caolis/windows/internal/app/lyrictext"
)

func TestStudioNavigationAndDock(t *testing.T) {
	track := domain.Track{ID: "one", Title: "Song (source)", Artist: "Artist", Path: "song.mp3"}
	for _, w := range []int{704, 800, 1024, 1200, 1920} {
		for _, h := range []int{400, 520, 720} {
			s := BuildScene(View{Page: "home", Lang: "ru", HasCurrent: true, Current: track, Tracks: []domain.Track{track}, Duration: 180}, w, h)
			for _, action := range []string{"page:home", "page:search", "page:wave", "page:liked", "page:library", "focus-search", "full", "toggle", "seek", "toggle-lyrics", "queue", "mini"} {
				found := false
				for i, e := range s.Items {
					if e.Action != action || !s.Focusable(i) {
						continue
					}
					b := e.Box
					if e.clip != (Rect{}) {
						b = b.Intersect(e.clip)
					}
					if got, _ := s.Hit(b.X+b.W/2, b.Y+b.H/2); got != action {
						t.Errorf("%dx%d: %s covered by %s", w, h, action, got)
					}
					found = true
				}
				if !found {
					t.Errorf("%dx%d: missing %s", w, h, action)
				}
			}
		}
	}
}

func TestStudioPagesAndScroll(t *testing.T) {
	tracks := make([]domain.Track, 6000)
	for i := range tracks {
		tracks[i] = domain.Track{ID: fmt.Sprint(i), Title: "Track " + fmt.Sprint(i), Artist: "Artist"}
	}
	for _, page := range []string{"home", "search", "wave", "library", "liked", "artist", "settings", "themes", "languages", "outputs", "quick-actions", "profile", "queue", "statistics", "why", "changelog", "updates", "full", "mini", "intro", "qr"} {
		v := View{Page: page, Lang: "ru", HasCurrent: true, Current: tracks[0], Tracks: tracks, Artist: "Artist", ArtistSummary: "Description", Profile: "Listener", QRPart: 1, QRParts: 2, QRCanLegacy: true, Duration: 180}
		s := BuildScene(v, 800, 560)
		if len(s.Items) == 0 {
			t.Errorf("%s: empty scene", page)
		}
		if len(s.Items) > 700 {
			t.Errorf("%s: unbounded scene with %d items", page, len(s.Items))
		}
		if s.MaxScroll > 0 {
			v.Scroll = s.MaxScroll
			end := BuildScene(v, 800, 560)
			if end.MaxScroll != s.MaxScroll {
				t.Errorf("%s: unstable scroll range", page)
			}
		}
	}
}

func TestStudioLyricsAndTransfer(t *testing.T) {
	for _, width := range []int{704, 1200} {
		scene := BuildScene(View{Page: "lyrics", OverlayPage: "full", LyricTitle: "Song", LyricArtist: "Singer"}, width, 560)
		var genius, edit Rect
		for _, element := range scene.Items {
			switch element.Action {
			case "open-genius-lyrics":
				genius = element.Box
			case "edit-lyrics":
				edit = element.Box
			}
		}
		if genius.W == 0 || edit.W == 0 || genius.X+genius.W > edit.X {
			t.Fatalf("lyrics footer controls overlap at %d px: %+v %+v", width, genius, edit)
		}
	}
	lines := []lyrictext.Line{{At: 0, Text: "First line"}, {At: 10, Text: "Second line"}, {At: 20, Text: "Third line"}}
	v := View{Page: "lyrics", OverlayPage: "full", HasCurrent: true, Current: domain.Track{ID: "one", Title: "Song"}, LyricLines: lines, LyricFollows: true, Position: 11}
	s := BuildScene(v, 1200, 720)
	if s.DrawerBounds.W <= 0 || len(s.LyricRows) != len(lines) {
		t.Fatal("missing lyric drawer")
	}
	for _, e := range s.Items[s.drawerStart:] {
		if e.Action == "lyric-seek:1" {
			if n := LyricVisualStep(e, 11); n <= 0 {
				t.Fatal("active line did not advance")
			}
			if action, _ := s.Hit(e.Box.X+e.Box.W/2, e.Box.Y+e.Box.H/2); action != e.Action {
				t.Fatal("line is not clickable")
			}
			base, panel := DrawerPaintScenes(s, 20, v)
			if len(base.Items) == 0 || len(panel.Items) == 0 {
				t.Fatal("missing animated layers")
			}
			return
		}
	}
	t.Fatal("missing timed lyric")
}

func TestStudioProfileRequiresIdentityForExport(t *testing.T) {
	for _, name := range []string{"", "Listener"} {
		s := BuildScene(View{Page: "profile", Profile: name}, 1200, 720)
		found := false
		for _, e := range s.Items {
			if e.Action == "export" {
				found = true
			}
		}
		if found != (name != "") {
			t.Fatalf("profile %q: export=%v", name, found)
		}
	}
}

func TestStudioCenteredGeometry(t *testing.T) {
	for _, w := range []int{800, 1200, 1920, 2560} {
		s := BuildScene(View{Page: "home", HasCurrent: true, Duration: 180}, w, 720)
		a := s.ScrollArea
		if abs := a.X - (w - a.X - a.W); abs < -1 || abs > 1 {
			t.Errorf("%d: unequal content gutters: %+v", w, a)
		}
		for _, e := range s.Items {
			if e.Action == "seek" && (e.Box.X*2+e.Box.W < w-2 || e.Box.X*2+e.Box.W > w+2) {
				t.Errorf("%d: seek bar is not centered: %+v", w, e.Box)
			}
		}
	}
}

func TestLyricRowsRemainSeekableAndFadeWithDistance(t *testing.T) {
	lines := make([]lyrictext.Line, 24)
	for i := range lines {
		lines[i] = lyrictext.Line{At: float64(i * 5), Text: fmt.Sprintf("Line %d", i)}
	}
	s := BuildScene(View{Page: "lyrics", OverlayPage: "home", LyricLines: lines, LyricFollows: true, Position: 30}, 1200, 720)
	count := 0
	for _, e := range s.Items {
		if len(e.Action) < len("lyric-seek:") || e.Action[:len("lyric-seek:")] != "lyric-seek:" {
			continue
		}
		if action, _ := s.Hit(e.Box.X+e.Box.W/2, e.Box.Y+e.Box.H/2); action != e.Action {
			t.Errorf("%s is covered by %s", e.Action, action)
		}
		count++
	}
	if count < 3 {
		t.Fatal("missing clickable timed lyrics")
	}
	if near, far := lyricDistanceFade(1, 16), lyricDistanceFade(8, 16); near >= far || far < .85 {
		t.Fatalf("unexpected fade: near %v, far %v", near, far)
	}
}

func TestFullPlayerGivesArtistRoom(t *testing.T) {
	track := domain.Track{ID: "one", Title: "Track", Artist: "Юпи"}
	scene := BuildScene(View{Page: "full", HasCurrent: true, Current: track, Duration: 180}, 1200, 720)
	for _, e := range scene.Items {
		if e.Action == "artist:"+track.Artist {
			if e.Box.W < 100 {
				t.Fatalf("artist label has insufficient width: %d", e.Box.W)
			}
			return
		}
	}
	t.Fatal("missing artist label")
}
