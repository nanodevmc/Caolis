package ui

import (
	"github.com/nanodevmc/caolis/windows/internal/app/localize"
)

import "fmt"

// addProfilePage lays out the profile, transfer controls and listening summary
// in the page's scrolling area. The player and navigation remain fixed.
func addProfilePage(s *Scene, v View, area Rect) int {
	t := func(key string) string { return localize.Translate(key, v.Lang) }
	x, y, w := area.X, area.Y, area.W
	pad := min(20, max(10, w/24))
	inner := max(1, w-2*pad)
	label := func(r Rect, value, color string, size int, bold bool) {
		s.add(Element{Kind: "text", Box: r, Text: value, color: color, size: size, bold: bold, wrap: true})
	}
	name, action := v.Profile, t("editProfile")
	if name == "" {
		name, action = t("noProfile"), t("createProfile")
	}
	// Give the identity and its primary action a consistent visual home.
	heroH := 158
	if inner < 430 {
		heroH = 186
	}
	s.panel(Rect{x, y, w, heroH}, "surface2", 20)
	s.panel(Rect{x + pad, y + pad, 46, 46}, "selected", 14)
	s.add(Element{Kind: "icon", Box: Rect{x + pad + 7, y + pad + 7, 32, 32}, Text: "account_circle", color: "accent", size: 31})
	s.label(Rect{x + pad + 58, y + pad - 1, max(1, inner-58), 26}, name, "text", 20, true, false)
	s.label(Rect{x + pad + 58, y + pad + 25, max(1, inner-58), 20}, t("localProfile"), "muted", 13, false, false)
	label(Rect{x + pad, y + pad + 53, inner, heroH - pad - 101}, t("profileAbout"), "muted", 14, false)
	s.button(Rect{x + pad, y + heroH - 48, min(inner, 190), 36}, action, "edit", "profile-edit", true)
	y += heroH + 14

	paired := inner >= 380
	buttonRows := 1
	if !paired {
		buttonRows = 2
	}
	if v.Profile != "" {
		buttonRows++
	}
	transferH := pad + 28 + 48 + buttonRows*40 + 10
	s.panel(Rect{x, y, w, transferH}, "surface2", 20)
	s.label(Rect{x + pad, y + pad - 2, inner, 28}, t("transferProfile"), "text", 18, true, false)
	label(Rect{x + pad, y + pad + 27, inner, 44}, t("transferAbout"), "muted", 14, false)
	by := y + pad + 76
	if v.Profile != "" {
		s.button(Rect{x + pad, by, min(inner, 300), 34}, t("export"), "qr_code", "export", true)
		by += 40
	}
	if paired {
		bw := min(220, (inner-8)/2)
		s.button(Rect{x + pad, by, bw, 34}, t("importQRImage"), "download", "import-qr", false)
		s.button(Rect{x + pad + bw + 8, by, bw, 34}, t("pasteTransfer"), "content_copy", "import", false)
	} else {
		s.button(Rect{x + pad, by, min(inner, 240), 34}, t("importQRImage"), "download", "import-qr", false)
		s.button(Rect{x + pad, by + 40, min(inner, 240), 34}, t("pasteTransfer"), "content_copy", "import", false)
	}
	y += transferH + 14

	// Counts are local. The lists also include preferences imported from a profile.
	columns := 1
	if inner >= 650 {
		columns = 3
	}
	groups := []struct {
		title string
		items []string
	}{{t("topArtists"), v.ProfileArtists}, {t("topGenres"), v.ProfileGenres}, {t("languageStats"), v.ProfileLanguages}}
	groupH := 100
	groupRows := (len(groups) + columns - 1) / columns
	statsH := pad + 30 + 54 + groupRows*groupH + 48
	s.panel(Rect{x, y, w, statsH}, "surface2", 20)
	s.label(Rect{x + pad, y + pad - 2, inner, 28}, t("profileListening"), "text", 18, true, false)
	mw := max(1, inner/2)
	s.label(Rect{x + pad, y + pad + 28, mw - 4, 23}, fmt.Sprint(v.ProfilePlays), "accent", 20, true, false)
	s.label(Rect{x + pad, y + pad + 51, mw - 4, 20}, t("profilePlays"), "muted", 12, false, false)
	s.label(Rect{x + pad + mw, y + pad + 28, mw, 23}, fmt.Sprint(v.ProfileTracks), "accent", 20, true, false)
	s.label(Rect{x + pad + mw, y + pad + 51, mw, 20}, t("profileTracks"), "muted", 12, false, false)
	gy := y + pad + 84
	for i, group := range groups {
		gw := inner / columns
		gx, yy := x+pad+(i%columns)*gw, gy+(i/columns)*groupH
		s.panel(Rect{gx, yy, max(1, gw-8), 1}, "surface3", 0)
		s.label(Rect{gx, yy + 4, max(1, gw-8), 23}, group.title, "text", 14, true, false)
		if len(group.items) == 0 {
			s.label(Rect{gx, yy + 29, max(1, gw-8), 23}, t("noStats"), "muted", 13, false, false)
		} else {
			for j, item := range group.items[:min(3, len(group.items))] {
				s.label(Rect{gx, yy + 27 + j*21, max(1, gw-8), 21}, item, "muted", 13, false, false)
			}
		}
	}
	s.button(Rect{x + pad, y + statsH - 43, min(inner, 320), 32}, t("statistics"), "analytics", "page:statistics", false)
	y += statsH + 10
	if v.Notice != "" {
		lines := titleLineCount(v.Notice, inner, 13)
		height := max(26, lines*18+4)
		label(Rect{x + pad, y, inner, height}, v.Notice, "muted", 13, false)
		y += height + 2
	}
	return y
}
