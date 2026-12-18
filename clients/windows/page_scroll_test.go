package main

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
			v := view{page: page, lang: "en", tracks: tracks, hasCurrent: true, current: tracks[0]}
			top := buildScene(v, size[0], size[1])
			if !top.pixelScroll || top.maxScroll <= 0 {
				t.Fatalf("%s %v: missing page scroll", page, size)
			}
			rowY := func(s scene, id string) (int, bool) {
				for _, e := range s.items {
					if e.kind == "row" && e.action == "play:"+id {
						return e.box.Y, true
					}
				}
				return 0, false
			}
			y, ok := rowY(top, "0")
			v.scroll = 12
			moved := buildScene(v, size[0], size[1])
			y2, ok2 := rowY(moved, "0")
			if !ok || !ok2 || y2 != y-12 {
				t.Fatalf("%s %v: row did not move with page: %d -> %d", page, size, y, y2)
			}
			v.scroll = top.maxScroll
			bottom := buildScene(v, size[0], size[1])
			if _, ok := rowY(bottom, "5999"); !ok || len(bottom.items) > 500 {
				t.Fatalf("%s %v: last row missing or too many elements: %d", page, size, len(bottom.items))
			}
			for _, e := range bottom.items {
				if e.clip != (rect{}) && e.box.Y < e.clip.Y {
					x := e.box.X + e.box.W/2
					if action, _ := bottom.hit(x, e.clip.Y-1); action == e.action && action != "" {
						t.Fatalf("%s: clipped action %q is still clickable", page, action)
					}
				}
			}
		}
	}
}
