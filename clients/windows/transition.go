package main

import "time"

const playerTransitionDuration = 240 * time.Millisecond
const drawerTransitionDuration = 220 * time.Millisecond

func clipSceneToWidth(s *scene, width int) {
	clip := rect{0, 0, width, s.height}
	items := make([]element, 0, len(s.items))
	for _, e := range s.items {
		if e.clip != (rect{}) {
			e.clip = e.clip.intersect(clip)
		} else {
			e.clip = clip
		}
		if b := e.box.intersect(e.clip); b.W > 0 && b.H > 0 {
			items = append(items, e)
		}
	}
	s.items = items
	if s.search != (rect{}) {
		s.search = s.search.intersect(clip)
	}
}

// Reflow the content as the panel enters the window. The final hit targets
// come from the same layout as the painted scene.
func drawerPaintScenes(s scene, offset int, v view) (scene, scene) {
	base := s
	base.items = s.items[:s.drawerStart]
	if offset > 0 {
		w := min(s.width, s.drawerBounds.X+offset)
		v.page, v.scroll, v.lyricsOpen, v.narrowPane = v.overlayPage, v.overlayScroll, true, w < 760
		if v.page == "" || v.page == "lyrics" {
			v.page = "home"
		}
		base = buildScene(v, w, s.height)
		clipSceneToWidth(&base, w)
	}
	drawer := scene{width: s.width, height: s.height, volume: s.volume}
	viewport := rect{0, 0, s.width, s.height}
	for _, e := range s.items[s.drawerStart:] {
		e.box.X += offset
		if e.clip != (rect{}) {
			e.clip.X += offset
			e.clip = e.clip.intersect(viewport)
		} else {
			e.clip = viewport
		}
		if e.box.intersect(e.clip).W > 0 && e.box.intersect(e.clip).H > 0 {
			drawer.items = append(drawer.items, e)
		}
	}
	return base, drawer
}

func drawerOffset(from, to int, elapsed time.Duration) int {
	t := max(0.0, min(1.0, float64(elapsed)/float64(drawerTransitionDuration)))
	if to == 0 {
		t = 1 - (1-t)*(1-t)*(1-t)
	} else {
		t = t * t * t
	}
	return from + int(float64(to-from)*t)
}

// Slide complete scenes within the window, retaining the original hit targets
// in the destination scene. The temporary scene is only used for painting.
func slideScene(s scene, offset int) scene {
	if offset == 0 {
		return s
	}
	viewport := rect{0, 0, s.width, s.height}
	items := make([]element, 0, len(s.items))
	for _, e := range s.items {
		e.box.Y += offset
		if e.clip != (rect{}) {
			e.clip.Y += offset
			e.clip = e.clip.intersect(viewport)
		} else {
			e.clip = viewport
		}
		if e.clip.W <= 0 || e.clip.H <= 0 || e.box.intersect(e.clip).H <= 0 {
			continue
		}
		items = append(items, e)
	}
	s.items = items
	return s
}

func slideOffset(height int, elapsed time.Duration, opening bool) int {
	t := max(0.0, min(1.0, float64(elapsed)/float64(playerTransitionDuration)))
	if opening {
		return int(float64(height) * (1 - t) * (1 - t) * (1 - t))
	}
	return int(float64(height) * t * t * t)
}

func playerExpansion(elapsed time.Duration, opening bool) float64 {
	t := max(0.0, min(1.0, float64(elapsed)/float64(playerTransitionDuration)))
	if opening {
		return 1 - (1-t)*(1-t)*(1-t)
	}
	return 1 - t*t*t
}

func interpolateRect(from, to rect, t float64) rect {
	lerp := func(a, b int) int { return int(float64(a) + float64(b-a)*t + 0.5) }
	return rect{lerp(from.X, to.X), lerp(from.Y, to.Y), max(1, lerp(from.W, to.W)), max(1, lerp(from.H, to.H))}
}

func visualAction(items []element, index int) string {
	e := items[index]
	if e.action != "" {
		return e.action
	}
	x, y := e.box.X+e.box.W/2, e.box.Y+e.box.H/2
	for _, target := range items {
		if (target.kind == "target" || target.kind == "button") && target.action != "" && target.box.has(x, y) {
			return target.action
		}
	}
	return ""
}

// Match the artwork, labels and controls to their positions in the in-app
// player. The background grows from the same pill that the controls leave.
func playerMorphScenes(base, full scene, expansion float64) (scene, scene, bool) {
	if base.playerBounds == (rect{}) || base.playerEnd <= base.playerStart {
		return base, full, false
	}
	if expansion >= 1 {
		return base, full, true
	}
	if expansion <= 0 {
		return base, scene{}, true
	}
	pill := base.playerBounds
	under := base
	under.items = make([]element, 0, len(base.items)-(base.playerEnd-base.playerStart))
	under.items = append(under.items, base.items[:base.playerStart]...)
	under.items = append(under.items, base.items[base.playerEnd:]...)
	foreground := scene{width: full.width, height: full.height, volume: full.volume}
	window := rect{0, 0, full.width, full.height}
	foreground.add(element{kind: "panel", box: interpolateRect(pill, window, expansion), background: "bg", radius: int(22 * (1 - expansion)), fade: 1 - expansion, fadeBg: "surface2"})
	matched := make(map[int]bool)
	for i, e := range full.items {
		if i == 0 || e.kind == "target" {
			continue
		}
		action := visualAction(full.items, i)
		match := -1
		for j := base.playerStart + 1; j < base.playerEnd; j++ {
			target := base.items[j]
			if matched[j] || target.kind != e.kind {
				continue
			}
			if e.kind == "art" && e.text == target.text ||
				e.kind == "text" && e.text != "" && e.text == target.text ||
				e.kind == "time" && e.text == target.text ||
				e.kind == "seekbar" ||
				action != "" && action == visualAction(base.items[base.playerStart:base.playerEnd], j-base.playerStart) && (e.kind == "button" || e.kind == "icon") {
				match = j
				break
			}
		}
		if match >= 0 {
			target := base.items[match]
			matched[match] = true
			e.box = interpolateRect(target.box, e.box, expansion)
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
			e := base.items[j]
			if matched[j] || e.kind == "target" {
				continue
			}
			e.fade, e.fadeBg = expansion/0.45, "surface2"
			foreground.add(e)
		}
	}
	return under, foreground, true
}
