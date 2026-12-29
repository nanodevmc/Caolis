package ui

import "testing"

func TestMiniControls(t *testing.T) {
	for _, size := range [][2]int{{300, 180}, {340, 184}, {500, 250}, {300, 250}, {500, 180}} {
		w, h := size[0], size[1]
		for _, quick := range [][]string{nil, {"like", "queue", "open-app", "settings"}, {"shuffle", "like", "queue", "previous", "next", "settings"}} {
			s := BuildScene(View{Page: "mini", HasCurrent: true, QuickActions: quick}, w, h)
			targets := map[string]Rect{}
			for _, e := range s.Items {
				if e.Action == "" {
					continue
				}
				b := e.Box
				if b.X < 6 || b.Y < 6 || b.X+b.W > w-6 || b.Y+b.H > h-6 {
					t.Fatalf("%v: %s outside safe area %+v", size, e.Action, b)
				}
				if got, _ := s.Hit(b.X+b.W/2, b.Y+b.H/2); got != e.Action {
					t.Fatalf("%v: %s hit %s", size, e.Action, got)
				}
				for name, r := range targets {
					if b.X < r.X+r.W && r.X < b.X+b.W && b.Y < r.Y+r.H && r.Y < b.Y+b.H {
						t.Fatalf("%v: %s overlaps %s", size, e.Action, name)
					}
				}
				if _, ok := targets[e.Action]; ok && e.Action != "full" {
					t.Fatalf("duplicate %s", e.Action)
				}
				targets[e.Action] = b
			}
			prev, play, next := targets["previous"], targets["toggle"], targets["next"]
			if play.X+play.W/2 != w/2 || prev.X+next.X+prev.W != 2*(w/2) || prev.Y+prev.H/2 != play.Y+play.H/2 || prev.Y != next.Y || prev.W == 0 || targets["seek"].W == 0 {
				t.Fatalf("%v: misaligned transport %+v", size, targets)
			}
		}
	}
}
