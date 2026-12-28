package ui

func favoriteArtistsPage(s *Scene, v View, r Rect) int {
	if len(v.FavoriteArtists) == 0 {
		s.text(Rect{r.X, r.Y, r.W, 36}, tr(v, "noFavoriteArtists"), "muted", 15, false, false)
		return r.Y + 40
	}
	y := r.Y
	for _, name := range v.FavoriteArtists {
		row := Rect{r.X, y, r.W, 48}
		s.plate(row, "surface", 10)
		s.add(Element{Kind: "icon", Box: Rect{r.X + 12, y + 12, 24, 24}, Text: "person", color: "accent", size: 22})
		s.text(Rect{r.X + 48, y, r.W - 96, 48}, name, "text", 16, true, false)
		s.icon(Rect{r.X + r.W - 40, y + 6, 32, 36}, "chevron_right", "artist:"+name, false)
		s.add(Element{Kind: "target", Box: row, Action: "artist:" + name})
		y += 56
	}
	return y
}
