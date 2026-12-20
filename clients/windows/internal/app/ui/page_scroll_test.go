package ui

import (
	"fmt"
	"testing"

	"github.com/nanodevmc/caolis/internal/domain"
)

func TestTrackPagesScrollTheirContent(t *testing.T) {
	tracks := make([]domain.Track, 6000)
	for i := range tracks {
		tracks[i] = domain.Track{ID: fmt.Sprint(i), Title: "Track", Artist: "Artist", Path: "track.mp3"}
	}
	for _, page := range []string{"home", "wave", "search", "artist", "liked", "library", "queue"} {
		for _, size := range [][2]int{{720, 440}, {800, 560}, {1200, 720}} {
			v := View{Page: page, Lang: "en", Tracks: tracks, HasCurrent: true, Current: tracks[0]}
			top := BuildScene(v, size[0], size[1])
			if !top.PixelScroll || top.MaxScroll <= 0 {
				t.Fatalf("%s %v: missing page scroll", page, size)
			}
			rowY := func(s Scene, id string) (int, bool) {
				for _, e := range s.Items {
					if e.Kind == "row" && e.Action == "play:"+id {
						return e.Box.Y, true
					}
				}
				return 0, false
			}
			y, ok := rowY(top, "0")
			v.Scroll = 12
			moved := BuildScene(v, size[0], size[1])
			y2, ok2 := rowY(moved, "0")
			if !ok || !ok2 || y2 != y-12 {
				t.Fatalf("%s %v: row did not move with page: %d -> %d", page, size, y, y2)
			}
			v.Scroll = top.MaxScroll
			bottom := BuildScene(v, size[0], size[1])
			if _, ok := rowY(bottom, "5999"); !ok || len(bottom.Items) > 500 {
				t.Fatalf("%s %v: last row missing or too many elements: %d", page, size, len(bottom.Items))
			}
			for _, e := range bottom.Items {
				if e.clip != (Rect{}) && e.Box.Y < e.clip.Y {
					x := e.Box.X + e.Box.W/2
					if action, _ := bottom.Hit(x, e.clip.Y-1); action == e.Action && action != "" {
						t.Fatalf("%s: clipped action %q is still clickable", page, action)
					}
				}
			}
		}
	}
}
