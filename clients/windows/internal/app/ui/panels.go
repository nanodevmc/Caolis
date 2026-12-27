package ui

import (
	"fmt"
	"slices"

	"github.com/nanodevmc/caolis/windows/internal/app/lyrictext"
)

func artistPage(s *Scene, v View, r Rect) int {
	words := wrapText(v.ArtistSummary, max(100, r.W-140), 16)
	h := max(104, len(words)*22+56)
	s.plate(Rect{r.X, r.Y, r.W, h}, "surface", 14)
	s.add(Element{Kind: "art", Box: Rect{r.X + 12, r.Y + 12, 76, 76}, Text: "artist:" + v.Artist, background: "surface3", radius: 10})
	s.add(Element{Kind: "text", Box: Rect{r.X + 104, r.Y + 12, r.W - 120, h - 52}, Text: v.ArtistSummary, color: "muted", size: 16, wrap: true})
	if v.ArtistURL != "" {
		s.control(Rect{r.X + 104, r.Y + h - 38, min(250, r.W-120), 30}, tr(v, "openWiki"), "open_in_new", "artist-link", false)
	}
	y := r.Y + h + 12
	like, dislike := "likeArtist", "dislikeArtist"
	if v.ArtistRating == 1 {
		like = "unlikeArtist"
	}
	if v.ArtistRating == -1 {
		dislike = "undoDislikeArtist"
	}
	s.control(Rect{r.X, y, 210, 34}, tr(v, like), "thumb_up", "artist-like", v.ArtistRating == 1)
	s.control(Rect{r.X + 218, y, 210, 34}, tr(v, dislike), "thumb_down", "artist-dislike", v.ArtistRating == -1)
	if len(v.Tracks) > 0 {
		s.control(Rect{r.X + 436, y, 130, 34}, tr(v, "playAll"), "play_arrow", "play-artist", true)
	}
	return y + 46
}

func profilePage(s *Scene, v View, r Rect) int {
	name := v.Profile
	if name == "" {
		name = tr(v, "noProfile")
	}
	s.plate(Rect{r.X, r.Y, r.W, 100}, "surface", 14)
	s.add(Element{Kind: "icon", Box: Rect{r.X + 16, r.Y + 18, 40, 40}, Text: "account_circle", color: "accent", size: 38})
	s.text(Rect{r.X + 68, r.Y + 12, r.W - 84, 32}, name, "text", 21, true, false)
	s.text(Rect{r.X + 68, r.Y + 44, r.W - 84, 22}, tr(v, "localProfile"), "muted", 14, false, false)
	s.control(Rect{r.X + 68, r.Y + 68, 260, 28}, tr(v, map[bool]string{true: "editProfile", false: "createProfile"}[v.Profile != ""]), "edit", "profile-edit", true)
	y := r.Y + 112
	s.text(Rect{r.X, y, r.W, 30}, tr(v, "transferProfile"), "text", 19, true, false)
	y += 36
	buttons := []struct{ k, icon, a string }{{"importQRImage", "download", "import-qr"}, {"pasteTransfer", "content_copy", "import"}}
	if v.Profile != "" {
		buttons = append([]struct{ k, icon, a string }{{"export", "qr_code", "export"}}, buttons...)
	}
	cols := max(1, min(len(buttons), (r.W+8)/230))
	bw := min(260, (r.W-(cols-1)*8)/cols)
	for i, b := range buttons {
		s.control(Rect{r.X + (i%cols)*(bw+8), y + (i/cols)*40, bw, 34}, tr(v, b.k), b.icon, b.a, b.a == "export")
	}
	y += ((len(buttons)+cols-1)/cols)*40 + 16
	s.plate(Rect{r.X, y, r.W, 132}, "surface", 14)
	s.text(Rect{r.X + 16, y + 8, r.W - 32, 26}, tr(v, "profileListening"), "text", 18, true, false)
	s.text(Rect{r.X + 16, y + 36, r.W/2 - 24, 24}, fmt.Sprint(v.ProfilePlays)+" · "+tr(v, "profilePlays"), "accent", 15, true, false)
	s.text(Rect{r.X + r.W/2, y + 36, r.W/2 - 16, 24}, fmt.Sprint(v.ProfileTracks)+" · "+tr(v, "profileTracks"), "accent", 15, true, false)
	s.control(Rect{r.X + 16, y + 80, 300, 34}, tr(v, "statistics"), "analytics", "page:statistics", false)
	y += 144
	for _, g := range []struct {
		k      string
		values []string
	}{{"topArtists", v.ProfileArtists}, {"topGenres", v.ProfileGenres}, {"languageStats", v.ProfileLanguages}} {
		s.text(Rect{r.X, y, r.W, 24}, tr(v, g.k), "text", 16, true, false)
		y += 26
		values := g.values
		if len(values) == 0 {
			values = []string{tr(v, "noStats")}
		}
		for _, value := range values {
			s.text(Rect{r.X + 12, y, r.W - 24, 24}, value, "muted", 14, false, false)
			y += 24
		}
		y += 12
	}
	if v.Notice != "" {
		height := max(28, len(wrapText(v.Notice, r.W, 14))*20)
		s.add(Element{Kind: "text", Box: Rect{r.X, y, r.W, height}, Text: v.Notice, color: "muted", size: 14, wrap: true})
		y += height + 4
	}
	return y
}

type settingRow struct {
	key, action, value, icon string
	selected                 bool
}

func settingsPage(s *Scene, v View, r Rect) int {
	r.W = min(r.W, 820)
	var rows []settingRow
	state := func(b bool) string {
		if b {
			return "on"
		}
		return "off"
	}
	switch v.Page {
	case "settings":
		rows = []settingRow{
			{"theme", "theme", v.Theme, "palette", false}, {"language", "language", v.Lang, "language", false},
			{"animations", "cycle-animations", v.Animations, "animation", false}, {"uiSounds", "toggle-ui-sounds", state(v.UISounds), "volume_up", v.UISounds},
			{"outputs", "outputs", "change", "speaker", false}, {"quickActions", "quick-actions", "change", "tune", false},
			{"autoplay", "toggle-autoplay", state(v.Autoplay), "play_circle_outline", v.Autoplay},
			{"recommend", "toggle-recommend", state(v.Recommend), "graphic_eq", v.Recommend},
			{"tray", "toggle-tray", state(v.Tray), "picture_in_picture_alt", v.Tray},
			{"updates", "page:updates", "open", "system_update", false}, {"changelog", "page:changelog", "open", "history", false},
		}
	case "themes":
		for _, k := range []string{"dark-ink", "dark-lime", "dark-ocean", "dark-violet", "dark-amber"} {
			rows = append(rows, settingRow{k, "choice:" + k, "", "palette", k == v.Theme})
		}
	case "languages":
		for _, k := range []string{"en", "ru"} {
			rows = append(rows, settingRow{k, "choice:" + k, "", "language", k == v.Lang})
		}
	case "quick-actions":
		for _, k := range []string{"like", "queue", "open-app", "settings", "shuffle", "previous", "next"} {
			rows = append(rows, settingRow{k, "quick:" + k, "", "tune", slices.Contains(v.QuickActions, k)})
		}
	case "outputs":
		rows = append(rows, settingRow{"systemOutput", "output-select:", "", "speaker", v.SelectedOutput == ""})
		for _, d := range v.Outputs {
			rows = append(rows, settingRow{d.Name, "output-select:" + d.ID, "", "speaker", d.ID == v.SelectedOutput})
		}
		if v.OutputStatus != "" {
			s.text(Rect{r.X, r.Y, r.W, 28}, v.OutputStatus, "muted", 14, false, false)
			r.Y += 32
		}
	case "updates":
		s.text(Rect{r.X, r.Y, r.W, 28}, tr(v, "version")+" "+v.AppVersion, "text", 18, true, false)
		s.text(Rect{r.X, r.Y + 30, r.W, 28}, v.UpdateStatus, "muted", 14, false, false)
		s.control(Rect{r.X, r.Y + 66, 180, 34}, tr(v, "checkUpdates"), "refresh", "check-updates", false)
		if v.UpdateAvailable && !v.UpdateBusy {
			action, key := "open-release", "openRelease"
			if v.UpdateInstallable {
				action, key = "install-update", "installUpdate"
			}
			s.control(Rect{r.X + 188, r.Y + 66, 200, 34}, tr(v, key), "download", action, true)
		}
		y := r.Y + 112
		for _, line := range v.InfoLines {
			height := max(30, len(wrapText(line, r.W-24, 15))*22+12)
			s.plate(Rect{r.X, y, r.W, height}, "surface", 8)
			s.add(Element{Kind: "text", Box: Rect{r.X + 12, y + 6, r.W - 24, height - 12}, Text: line, color: "text", size: 15, wrap: true})
			y += height + 8
		}
		return y
	}
	y := r.Y
	for i, o := range rows {
		if v.Page == "settings" {
			section := ""
			switch i {
			case 0:
				section = "interfaceSection"
			case 4:
				section = "playbackSection"
			case 6:
				section = "recommendationSection"
			case 9:
				section = "maintenanceSection"
			}
			if section != "" {
				if i > 0 {
					y += 16
				}
				s.text(Rect{r.X, y, r.W, 26}, tr(v, section), "muted", 14, true, false)
				y += 30
			}
		}
		b := Rect{r.X, y, r.W, 48}
		s.plate(b, "surface", 4)
		s.plate(Rect{b.X + 48, b.Y + b.H - 1, b.W - 48, 1}, "surface3", 0)
		s.add(Element{Kind: "icon", Box: Rect{b.X + 12, b.Y + 10, 28, 28}, Text: o.icon, color: "muted", size: 20})
		name := tr(v, o.key)
		if name == o.key {
			name = o.key
		}
		s.text(Rect{b.X + 52, b.Y, b.W - 190, b.H}, name, "text", 15, false, false)
		if o.value != "" {
			s.text(Rect{b.X + b.W - 132, b.Y, 116, b.H}, tr(v, o.value), "muted", 13, false, true)
		}
		if o.selected {
			s.plate(Rect{b.X + b.W - 5, b.Y + 10, 3, 28}, "accent", 1)
		}
		s.add(Element{Kind: "target", Box: b, Action: o.action})
		y += 48
	}
	if v.Page == "outputs" {
		s.control(Rect{r.X, y, 150, 34}, tr(v, "refresh"), "refresh", "output-refresh", false)
		y += 42
	}
	if v.Page == "settings" {
		s.text(Rect{r.X, y, r.W, 26}, tr(v, "volume"), "muted", 14, false, false)
		s.slider(Rect{r.X, y + 30, min(320, r.W), 20}, v.Volume)
		y += 58
	}
	if v.Notice != "" {
		s.text(Rect{r.X, y, r.W, 28}, v.Notice, "muted", 14, false, false)
		y += 32
	}
	return y
}

func welcomePage(s *Scene, v View, w, h int) {
	b := Rect{max(16, (w-520)/2), max(12, (h-280)/2), min(520, w-32), min(280, h-24)}
	s.plate(b, "surface", 16)
	s.add(Element{Kind: "logo", Box: Rect{b.X + 24, b.Y + 20, 40, 40}})
	n := min(3, max(1, v.Intro))
	s.text(Rect{b.X + 80, b.Y + 20, b.W - 104, 40}, fmt.Sprintf("Caolis   %02d / 03", n), "accent", 15, true, false)
	s.text(Rect{b.X + 24, b.Y + 76, b.W - 48, 40}, tr(v, fmt.Sprintf("intro%d", n)), "text", 23, true, false)
	s.add(Element{Kind: "text", Box: Rect{b.X + 24, b.Y + 122, b.W - 48, 60}, Text: tr(v, fmt.Sprintf("introSub%d", n)), color: "muted", size: 16, wrap: true})
	s.control(Rect{b.X + 24, b.Y + b.H - 50, 110, 34}, tr(v, "skip"), "", "intro-skip", false)
	key := "next"
	if n == 3 {
		key = "finish"
	}
	s.control(Rect{b.X + b.W - 144, b.Y + b.H - 50, 120, 34}, tr(v, key), "", "intro-next", true)
}

func transferPage(s *Scene, v View, w, h int) {
	s.icon(Rect{16, 12, 36, 36}, "arrow_back", "back", false)
	s.text(Rect{64, 8, w - 80, 44}, tr(v, "profile"), "text", 22, true, false)
	size := max(80, min(340, min(h-90, w/2-30)))
	s.add(Element{Kind: "qr", Box: Rect{(w/2 - size) / 2, max(56, (h-size)/2), size, size}, Text: tr(v, "qrRenderFailed")})
	x, y, rw := w/2+8, max(56, (h-280)/2), w/2-24
	s.text(Rect{x, y, rw, 24}, tr(v, "code"), "muted", 14, false, false)
	s.text(Rect{x, y + 26, rw, 32}, v.Qr, "accent", 21, true, false)
	key := "qrHelp"
	if !v.QRLegacy && v.QRParts > 1 {
		key = "qrPartsHelp"
	}
	s.add(Element{Kind: "text", Box: Rect{x, y + 62, rw, 56}, Text: tr(v, key), color: "muted", size: 14, wrap: true})
	if !v.QRLegacy && v.QRParts > 1 {
		s.text(Rect{x, y + 120, rw, 24}, fmt.Sprintf("%d / %d", v.QRPart, v.QRParts), "text", 14, true, false)
		if v.QRPart > 1 {
			s.icon(Rect{x, y + 148, 32, 28}, "chevron_left", "qr-prev", false)
		}
		if v.QRPart < v.QRParts {
			s.icon(Rect{x + 40, y + 148, 32, 28}, "chevron_right", "qr-next", false)
		}
	}
	s.control(Rect{x, y + 182, min(210, rw), 30}, tr(v, "saveQRImage"), "download", "save-qr", true)
	s.control(Rect{x, y + 218, min(210, rw), 30}, tr(v, "copyQR"), "content_copy", "copy-qr", false)
	if v.QRCanLegacy {
		key := "qrLegacy"
		if v.QRLegacy {
			key = "qrCompact"
		}
		s.control(Rect{x, y + 254, min(210, rw), 30}, tr(v, key), "qr_code", "qr-legacy", false)
	}
	if v.Notice != "" {
		s.text(Rect{16, h - 28, w - 32, 22}, v.Notice, "muted", 13, false, true)
	}
}

func wrapText(text string, width, size int) []string {
	rows, _ := wrapLyrics([]lyrictext.Line{{Text: text}}, width, size)
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = r.text
	}
	return out
}
