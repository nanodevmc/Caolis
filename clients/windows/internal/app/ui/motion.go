package ui

import "time"

func progress(elapsed, duration time.Duration) float64 {
	return max(0.0, min(1.0, float64(elapsed)/float64(duration)))
}
func DrawerOffset(from, to int, elapsed time.Duration) int {
	t := progress(elapsed, DrawerTransitionDuration)
	if to == 0 {
		t = 1 - (1-t)*(1-t)*(1-t)
	} else {
		t = t * t * t
	}
	return from + int(float64(to-from)*t)
}
func PlayerExpansion(elapsed time.Duration, opening bool) float64 {
	t := progress(elapsed, PlayerTransitionDuration)
	if opening {
		return 1 - (1-t)*(1-t)*(1-t)
	}
	return 1 - t*t*t
}
func SlideOffset(height int, elapsed time.Duration, opening bool) int {
	return int(float64(height) * (1 - PlayerExpansion(elapsed, opening)))
}
func shift(e Element, dx, dy int, clip Rect) (Element, bool) {
	e.Box.X += dx
	e.Box.Y += dy
	if e.clip != (Rect{}) {
		e.clip.X += dx
		e.clip.Y += dy
		e.clip = e.clip.Intersect(clip)
	} else {
		e.clip = clip
	}
	b := e.Box.Intersect(e.clip)
	return e, b.W > 0 && b.H > 0
}
func SlideScene(s Scene, offset int) Scene {
	if offset == 0 {
		return s
	}
	out := s
	out.Items = nil
	for _, e := range s.Items {
		if moved, ok := shift(e, 0, offset, Rect{0, 0, s.Width, s.Height}); ok {
			out.Items = append(out.Items, moved)
		}
	}
	return out
}
func DrawerPaintScenes(s Scene, offset int, v View) (Scene, Scene) {
	base := s
	base.Items = s.Items[:s.drawerStart]
	if offset > 0 {
		v.Page = v.OverlayPage
		if v.Page == "" || v.Page == "lyrics" {
			v.Page = "home"
		}
		v.Scroll, v.lyricsOpen = v.OverlayScroll, true
		base = BuildScene(v, min(s.Width, s.DrawerBounds.X+offset), s.Height)
	}
	panel := Scene{Width: s.Width, Height: s.Height, Volume: s.Volume}
	for _, e := range s.Items[s.drawerStart:] {
		if moved, ok := shift(e, offset, 0, Rect{0, 0, s.Width, s.Height}); ok {
			panel.Items = append(panel.Items, moved)
		}
	}
	return base, panel
}
func interpolateRect(a, b Rect, t float64) Rect {
	mix := func(x, y int) int { return int(float64(x) + float64(y-x)*t + .5) }
	return Rect{mix(a.X, b.X), mix(a.Y, b.Y), max(1, mix(a.W, b.W)), max(1, mix(a.H, b.H))}
}
func PlayerMorphScenes(base, full Scene, t float64) (Scene, Scene, bool) {
	if base.playerEnd <= base.playerStart {
		return base, full, false
	}
	if t >= 1 {
		return base, full, true
	}
	if t <= 0 {
		return base, Scene{}, true
	}
	under := base
	under.Items = make([]Element, 0, len(base.Items))
	under.Items = append(under.Items, base.Items[:base.playerStart]...)
	under.Items = append(under.Items, base.Items[base.playerEnd:]...)
	front := Scene{Width: full.Width, Height: full.Height, Volume: full.Volume}
	front.add(Element{Kind: "panel", Box: interpolateRect(base.playerBounds, Rect{0, 0, full.Width, full.Height}, t), background: "bg", radius: int(12 * (1 - t))})
	for _, e := range full.Items[1:] {
		if e.Kind == "target" {
			continue
		}
		if e.Kind == "art" {
			e.Box = interpolateRect(Rect{16, base.playerBounds.Y + 14, 64, 64}, e.Box, t)
		} else {
			e.fade = 1 - t
			e.fadeBg = "bg"
		}
		front.add(e)
	}
	return under, front, true
}
