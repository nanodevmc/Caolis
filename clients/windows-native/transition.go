package main

import "time"

const playerTransitionDuration = 240 * time.Millisecond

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
