package ui

import "fmt"

func addProfilePage(s *Scene, v View, area Rect) int {
	x, y, w := area.X, area.Y, area.W
	s.panel(Rect{x, y, w, 112}, "surface", 12)
	s.add(Element{Kind: "icon", Box: Rect{x + 16, y + 18, 36, 36}, Text: "account_circle", color: "accent", size: 32})
	name := v.Profile
	if name == "" {
		name = tr(v, "noProfile")
	}
	s.label(Rect{x + 64, y + 12, w - 80, 30}, name, "text", 20, true, false)
	s.label(Rect{x + 64, y + 42, w - 80, 24}, tr(v, "localProfile"), "muted", 14, false, false)
	key := "editProfile"
	if v.Profile == "" {
		key = "createProfile"
	}
	s.button(Rect{x + 16, y + 72, min(180, w-32), 30}, tr(v, key), "edit", "profile-edit", true)
	y += 124
	buttons := []struct{ key, icon, action string }{{"importQRImage", "download", "import-qr"}, {"pasteTransfer", "content_copy", "import"}}
	if v.Profile != "" {
		buttons = append([]struct{ key, icon, action string }{{"export", "qr_code", "export"}}, buttons...)
	}
	columns := len(buttons)
	if w < 740 {
		columns = min(2, len(buttons))
	}
	if w < 440 {
		columns = 1
	}
	transferH := 112 + ((len(buttons)-1)/columns)*36
	s.panel(Rect{x, y, w, transferH}, "surface", 12)
	s.label(Rect{x + 16, y + 8, w - 32, 26}, tr(v, "transferProfile"), "text", 17, true, false)
	s.label(Rect{x + 16, y + 34, w - 32, 24}, tr(v, "transferAbout"), "muted", 13, false, false)
	for i, b := range buttons {
		bw := min(250, max(1, (w-32-(columns-1)*8)/columns))
		s.button(Rect{x + 16 + (i%columns)*(bw+8), y + 68 + (i/columns)*36, bw, 30}, tr(v, b.key), b.icon, b.action, b.action == "export")
	}
	y += transferH + 12
	groups := []struct {
		title  string
		values []string
	}{{"topArtists", v.ProfileArtists}, {"topGenres", v.ProfileGenres}, {"languageStats", v.ProfileLanguages}}
	columns = 1
	if w >= 680 {
		columns = 3
	}
	groupH := 96
	statsH := 104 + ((len(groups)+columns-1)/columns)*groupH + 48
	s.panel(Rect{x, y, w, statsH}, "surface", 12)
	s.label(Rect{x + 16, y + 8, w - 32, 28}, tr(v, "profileListening"), "text", 18, true, false)
	s.label(Rect{x + 16, y + 38, w/2 - 20, 28}, fmt.Sprint(v.ProfilePlays), "accent", 20, true, false)
	s.label(Rect{x + w/2, y + 38, w/2 - 16, 28}, fmt.Sprint(v.ProfileTracks), "accent", 20, true, false)
	s.label(Rect{x + 16, y + 66, w/2 - 20, 22}, tr(v, "profilePlays"), "muted", 13, false, false)
	s.label(Rect{x + w/2, y + 66, w/2 - 16, 22}, tr(v, "profileTracks"), "muted", 13, false, false)
	for i, g := range groups {
		gw := (w - 32) / columns
		gx, gy := x+16+(i%columns)*gw, y+100+(i/columns)*groupH
		s.panel(Rect{gx, gy, max(1, gw-8), 1}, "surface3", 0)
		s.label(Rect{gx, gy + 4, max(1, gw-8), 22}, tr(v, g.title), "text", 14, true, false)
		if len(g.values) == 0 {
			s.label(Rect{gx, gy + 26, max(1, gw-8), 22}, tr(v, "noStats"), "muted", 13, false, false)
		}
		for j, value := range g.values[:min(3, len(g.values))] {
			s.label(Rect{gx, gy + 26 + j*20, max(1, gw-8), 20}, value, "muted", 13, false, false)
		}
	}
	s.button(Rect{x + 16, y + statsH - 42, min(320, w-32), 34}, tr(v, "statistics"), "analytics", "page:statistics", false)
	y += statsH + 12
	if v.Notice != "" {
		lines := titleLineCount(v.Notice, w, 14)
		h := max(28, lines*22)
		s.add(Element{Kind: "text", Box: Rect{x, y, w, h}, Text: v.Notice, color: "muted", size: 14, wrap: true})
		y += h
	}
	return y
}
