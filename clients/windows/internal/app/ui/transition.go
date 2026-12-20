package ui

import "time"

const PlayerTransitionDuration = 240 * time.Millisecond
const DrawerTransitionDuration = 220 * time.Millisecond

func clipSceneToWidth(s *Scene, width int) {
	clip := Rect{0, 0, width, s.Height}
	items := make([]Element, 0, len(s.Items))
	for _, e := range s.Items {
		if e.clip != (Rect{}) {
			e.clip = e.clip.Intersect(clip)
		} else {
			e.clip = clip
		}
		if b := e.Box.Intersect(e.clip); b.W > 0 && b.H > 0 {
			items = append(items, e)
		}
	}
	s.Items = items
	if s.Search != (Rect{}) {
		s.Search = s.Search.Intersect(clip)
	}
}

// Reflow the content as the panel enters the window. The final hit targets
// come from the same layout as the painted scene.
func DrawerPaintScenes(s Scene, offset int, v View) (Scene, Scene) {
	base := s
	base.Items = s.Items[:s.drawerStart]
	if offset > 0 {
		w := min(s.Width, s.DrawerBounds.X+offset)
		v.Page, v.Scroll, v.lyricsOpen, v.narrowPane = v.OverlayPage, v.OverlayScroll, true, w < 760
		if v.Page == "" || v.Page == "lyrics" {
			v.Page = "home"
		}
		base = BuildScene(v, w, s.Height)
		clipSceneToWidth(&base, w)
	}
	drawer := Scene{Width: s.Width, Height: s.Height, Volume: s.Volume}
	viewport := Rect{0, 0, s.Width, s.Height}
	for _, e := range s.Items[s.drawerStart:] {
		e.Box.X += offset
		if e.clip != (Rect{}) {
			e.clip.X += offset
			e.clip = e.clip.Intersect(viewport)
		} else {
			e.clip = viewport
		}
		if e.Box.Intersect(e.clip).W > 0 && e.Box.Intersect(e.clip).H > 0 {
			drawer.Items = append(drawer.Items, e)
		}
	}
	return base, drawer
}

func DrawerOffset(from, to int, elapsed time.Duration) int {
	t := max(0.0, min(1.0, float64(elapsed)/float64(DrawerTransitionDuration)))
	if to == 0 {
		t = 1 - (1-t)*(1-t)*(1-t)
	} else {
		t = t * t * t
	}
	return from + int(float64(to-from)*t)
}

// Slide complete scenes within the window, retaining the original hit targets
// in the destination scene. The temporary scene is only used for painting.
func SlideScene(s Scene, offset int) Scene {
	if offset == 0 {
		return s
	}
	viewport := Rect{0, 0, s.Width, s.Height}
	items := make([]Element, 0, len(s.Items))
	for _, e := range s.Items {
		e.Box.Y += offset
		if e.clip != (Rect{}) {
			e.clip.Y += offset
			e.clip = e.clip.Intersect(viewport)
		} else {
			e.clip = viewport
		}
		if e.clip.W <= 0 || e.clip.H <= 0 || e.Box.Intersect(e.clip).H <= 0 {
			continue
		}
		items = append(items, e)
	}
	s.Items = items
	return s
}

func SlideOffset(height int, elapsed time.Duration, opening bool) int {
	t := max(0.0, min(1.0, float64(elapsed)/float64(PlayerTransitionDuration)))
	if opening {
		return int(float64(height) * (1 - t) * (1 - t) * (1 - t))
	}
	return int(float64(height) * t * t * t)
}

func PlayerExpansion(elapsed time.Duration, opening bool) float64 {
	t := max(0.0, min(1.0, float64(elapsed)/float64(PlayerTransitionDuration)))
	if opening {
		return 1 - (1-t)*(1-t)*(1-t)
	}
	return 1 - t*t*t
}

func interpolateRect(from, to Rect, t float64) Rect {
	lerp := func(a, b int) int { return int(float64(a) + float64(b-a)*t + 0.5) }
	return Rect{lerp(from.X, to.X), lerp(from.Y, to.Y), max(1, lerp(from.W, to.W)), max(1, lerp(from.H, to.H))}
}

func visualAction(items []Element, index int) string {
	e := items[index]
	if e.Action != "" {
		return e.Action
	}
	x, y := e.Box.X+e.Box.W/2, e.Box.Y+e.Box.H/2
	for _, target := range items {
		if (target.Kind == "target" || target.Kind == "button") && target.Action != "" && target.Box.Has(x, y) {
			return target.Action
		}
	}
	return ""
}

// Match the artwork, labels and controls to their positions in the in-app
// player. The background grows from the same pill that the controls leave.
func PlayerMorphScenes(base, full Scene, expansion float64) (Scene, Scene, bool) {
	if base.playerBounds == (Rect{}) || base.playerEnd <= base.playerStart {
		return base, full, false
	}
	if expansion >= 1 {
		return base, full, true
	}
	if expansion <= 0 {
		return base, Scene{}, true
	}
	pill := base.playerBounds
	under := base
	under.Items = make([]Element, 0, len(base.Items)-(base.playerEnd-base.playerStart))
	under.Items = append(under.Items, base.Items[:base.playerStart]...)
	under.Items = append(under.Items, base.Items[base.playerEnd:]...)
	foreground := Scene{Width: full.Width, Height: full.Height, Volume: full.Volume}
	window := Rect{0, 0, full.Width, full.Height}
	foreground.add(Element{Kind: "panel", Box: interpolateRect(pill, window, expansion), background: "bg", radius: int(22 * (1 - expansion)), fade: 1 - expansion, fadeBg: "surface2"})
	matched := make(map[int]bool)
	for i, e := range full.Items {
		if i == 0 || e.Kind == "target" {
			continue
		}
		action := visualAction(full.Items, i)
		match := -1
		for j := base.playerStart + 1; j < base.playerEnd; j++ {
			target := base.Items[j]
			if matched[j] || target.Kind != e.Kind {
				continue
			}
			if e.Kind == "art" && e.Text == target.Text ||
				e.Kind == "text" && e.Text != "" && e.Text == target.Text ||
				e.Kind == "time" && e.Text == target.Text ||
				e.Kind == "seekbar" ||
				action != "" && action == visualAction(base.Items[base.playerStart:base.playerEnd], j-base.playerStart) && (e.Kind == "button" || e.Kind == "icon") {
				match = j
				break
			}
		}
		if match >= 0 {
			target := base.Items[match]
			matched[match] = true
			e.Box = interpolateRect(target.Box, e.Box, expansion)
			e.size = max(9, int(float64(target.size)+(float64(e.size-target.size))*expansion))
			e.radius = int(float64(target.radius) + float64(e.radius-target.radius)*expansion)
		} else {
			// Header and secondary controls disappear early in the collapse.
			e.fade = min(1.0, (1-expansion)*3)
			e.fadeBg = "bg"
		}
		if e.fade < 1 {
			foreground.add(e)
		}
	}
	if expansion < 0.45 {
		for j := base.playerStart + 1; j < base.playerEnd; j++ {
			e := base.Items[j]
			if matched[j] || e.Kind == "target" {
				continue
			}
			e.fade, e.fadeBg = expansion/0.45, "surface2"
			foreground.add(e)
		}
	}
	return under, foreground, true
}
