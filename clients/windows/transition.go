package main

import "time"

const playerTransitionDuration = 240 * time.Millisecond
const drawerTransitionDuration = 220 * time.Millisecond

// Only the drawer is moved. The underlying scene remains in place and keeps
// its normal hit targets once the transition finishes.
func drawerPaintScenes(s scene, offset int) (scene, scene) {
	base := s
	base.items = s.items[:s.drawerStart]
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
