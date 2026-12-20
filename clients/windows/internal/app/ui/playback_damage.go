package ui

// seekPixel returns the displayed position of the seek handle.
func SeekPixel(position, duration float64, width int) int {
	if duration <= 0 || width <= 0 {
		return 0
	}
	return int(float64(width) * max(0, min(1, position/duration)))
}
