package main

import (
	"fmt"
	"math"
	"strings"

	"github.com/nanodevmc/caolis/internal/domain"
)

type rect struct{ X, Y, W, H int }

func (r rect) has(x, y int) bool {
	return r.W > 0 && r.H > 0 && x >= r.X && y >= r.Y && x < r.X+r.W && y < r.Y+r.H
}
func (r rect) inset(n int) rect { return rect{r.X + n, r.Y + n, max(0, r.W-2*n), max(0, r.H-2*n)} }
func (r rect) intersect(b rect) rect {
	x, y := max(r.X, b.X), max(r.Y, b.Y)
	return rect{x, y, max(0, min(r.X+r.W, b.X+b.W)-x), max(0, min(r.Y+r.H, b.Y+b.H)-y)}
}

type element struct {
	kind, text, color, background, action string
	box, clip                             rect
	size, radius                          int
	bold, center, hasIcon, wrap           bool
	lyricStart, lyricEnd                  float64
	lyricOffset, lyricChars, lyricTotal   int
	fade                                  float64
	fadeBg                                string
}
type scene struct {
	items                    []element
	width, height, maxScroll int
	search, scrollArea       rect
	pixelScroll              bool
	lyricRows                []int
	volume                   float64
	drawerStart              int
	drawerBounds             rect
	baseMaxScroll            int
	basePixelScroll          bool
	baseScrollArea           rect
	playerBounds             rect
	playerStart, playerEnd   int
}

func (s *scene) add(e element) {
	if e.box.W > 0 && e.box.H > 0 {
		s.items = append(s.items, e)
	}
}
func (s *scene) panel(r rect, color string, radius int) {
	s.add(element{kind: "panel", box: r, background: color, radius: radius})
}
func (s *scene) label(r rect, text, color string, size int, bold, center bool) {
	s.add(element{kind: "text", box: r, text: text, color: color, size: size, bold: bold, center: center})
}

func addLanguageStats(s *scene, box rect, labels []string, empty string, font int) int {
	if len(labels) == 0 {
		s.label(box, empty, "muted", font, false, false)
		return box.H
	}
	columns := 1
	if box.W >= 350 {
		columns = 2
	}
	width := box.W / columns
	for i, label := range labels {
		s.label(rect{box.X + (i%columns)*width, box.Y + (i/columns)*box.H, width - 8, box.H}, label, "muted", font, false, false)
	}
	return ((len(labels) + columns - 1) / columns) * box.H
}
func (s *scene) button(r rect, text, icon, action string, active bool) {
	bg, fg := "surface2", "text"
	if active {
		bg, fg = "accent", "onAccent"
	}
	s.add(element{kind: "button", box: r, text: text, color: fg, background: bg, action: action, radius: min(r.W, r.H) / 2, size: 14, hasIcon: icon != ""})
	if icon != "" {
		x := r.X + 10
		if text == "" {
			x = r.X + (r.W-24)/2
		}
		s.add(element{kind: "icon", box: rect{x, r.Y + (r.H-24)/2, 24, 24}, text: icon, color: fg, size: 22})
	}
}
func (s *scene) flatButton(r rect, icon, action string, active bool) {
	color := "muted"
	if active {
		color = "accent"
	}
	s.add(element{kind: "icon", box: r, text: icon, color: color, size: 23})
	s.add(element{kind: "target", box: r, action: action})
}
func (s scene) hit(x, y int) (string, rect) {
	for i := len(s.items) - 1; i >= 0; i-- {
		e := s.items[i]
		if e.action != "" && e.box.has(x, y) && (e.clip == (rect{}) || e.clip.has(x, y)) {
			return e.action, e.box
		}
	}
	return "", rect{}
}

func (s scene) focusable(index int) bool {
	e := s.items[index]
	if e.action == "" || e.action == "lyrics-panel" {
		return false
	}
	if e.clip != (rect{}) && !e.clip.has(e.box.X+e.box.W/2, e.box.Y+e.box.H/2) {
		return false
	}
	if s.drawerBounds != (rect{}) && index < s.drawerStart {
		b := e.box
		if e.clip != (rect{}) {
			b = b.intersect(e.clip)
		}
		if s.drawerBounds.has(b.X+b.W/2, b.Y+b.H/2) {
			return false
		}
	}
	return true
}

type view struct {
	page, lang, theme, query, notice, artist, profile       string
	artistSummary, artistURL                                string
	outputStatus                                            string
	tracks                                                  []domain.Track
	current                                                 domain.Track
	hasCurrent, playing, loading, searching, scanning, wave bool
	ranking                                                 bool
	artistLoading                                           bool
	position, duration, volume                              float64
	levels                                                  [64]float64
	scroll                                                  int
	lyricLines                                              []lyricLine
	wrappedLyrics                                           []lyricDisplayLine
	lyricStarts                                             []int
	lyricsWrapped                                           bool
	lyricLoading                                            bool
	intro                                                   int
	qr                                                      string
	tray, recommend, autoplay, shuffle, repeat              bool
	outputs                                                 []outputDevice
	selectedOutput                                          string
	overlayPage, lyricTitle, lyricArtist, lyricSource       string
	overlayScroll                                           int
	lyricFollows                                            bool
	lyricsOpen, narrowPane                                  bool
	animations                                              string
	quickActions                                            []string
	profileLanguages                                        []string
	profileArtists, profileGenres                           []string
	profilePlays, profileTracks                             int
	infoLines                                               []string
	appVersion, updateStatus                                string
	updateAvailable, updateInstallable, updateBusy          bool
}

var words = map[string][2]string{
	"home": {"Home", "Главная"}, "search": {"Search", "Поиск"}, "wave": {"My Wave", "Моя волна"}, "liked": {"Liked", "Избранное"}, "library": {"Library", "Медиатека"}, "settings": {"Settings", "Настройки"}, "folder": {"Add folder", "Добавить папку"}, "collection": {"Your collection", "Твоя коллекция"}, "personal": {"Personal audio", "Личная музыка"},
	"homeTitle": {"Your music", "Твоя музыка"}, "homeSub": {"Your library and listening recommendations", "Медиатека и рекомендации по прослушиваниям"}, "waveTitle": {"A mix based on your listening", "Микс по твоим прослушиваниям"}, "playWave": {"Play My Wave", "Запустить мою волну"}, "now": {"Now playing", "Сейчас играет"}, "forYou": {"For you", "Для тебя"}, "forYouSub": {"Based on your listening", "Подборка учитывает твои прослушивания"},
	"searchTitle": {"Track search", "Поиск треков"}, "searchSub": {"Your library and online sources", "Медиатека и онлайн-источники"}, "searchHint": {"Search your library and online", "Поиск треков в медиатеке и онлайн"}, "empty": {"No tracks yet", "Треков пока нет"}, "searching": {"Searching…", "Поиск…"}, "loading": {"Loading…", "Загрузка…"}, "scan": {"Scanning library…", "Сканирование медиатеки…"},
	"queue": {"Queue", "Очередь"}, "lyrics": {"Lyrics", "Текст песни"}, "noLyrics": {"Lyrics were not found", "Текст песни не найден"}, "profile": {"Profile", "Профиль"}, "back": {"Back", "Назад"}, "theme": {"Theme", "Тема"}, "language": {"Language", "Язык"}, "tray": {"Hide to tray on close", "Скрывать в трей при закрытии"}, "recommend": {"Keep recommendations in tray", "Рекомендации в трее"}, "autoplay": {"Autoplay", "Автовоспроизведение"}, "volume": {"Volume", "Громкость"}, "mini": {"Mini player", "Мини-плеер"}, "name": {"Profile name", "Имя профиля"}, "save": {"Save", "Сохранить"}, "export": {"Create transfer QR", "Создать QR для переноса"}, "import": {"Import profile", "Импорт профиля"}, "code": {"Transfer code", "Код переноса"}, "payload": {"QR payload", "Данные QR"}, "noProfile": {"No profile yet", "Профиль ещё не создан"}, "artist": {"Artist", "Исполнитель"}, "openWiki": {"Open artist page", "Открыть страницу исполнителя"}, "next": {"Next", "Далее"}, "skip": {"Skip", "Пропустить"}, "intro1": {"Music on your terms", "Музыка на твоих условиях"}, "intro2": {"Discover your sound", "Открой свой звук"}, "intro3": {"Controls close at hand", "Управление под рукой"}, "introSub1": {"Add a music folder to start your library.", "Добавь папку с музыкой, чтобы начать."}, "introSub2": {"Your listening shapes My Wave.", "Твои прослушивания формируют Мою волну."}, "introSub3": {"Use the player, queue and tray from anywhere.", "Управляй плеером, очередью и треем."}, "finish": {"Finish", "Готово"}, "close": {"Close", "Закрыть"},
}

func init() {
	for k, v := range map[string][2]string{
		"qrTooLarge":     {"This profile is too large for a QR code.", "Профиль слишком большой для QR-кода."},
		"qrRenderFailed": {"Could not display the QR code", "Не удалось показать QR-код"},
		"localProfile":   {"Local profile", "Локальный профиль"},
		"profileAbout":   {"Your preferences and listening history stay on this device. Transfer them with an encrypted QR code.", "Предпочтения и история остаются на устройстве. Для переноса используй зашифрованный QR-код."},
		"createProfile":  {"Create profile", "Создать профиль"}, "editProfile": {"Edit profile", "Изменить профиль"},
		"transferProfile":  {"Profile transfer", "Перенос профиля"},
		"transferAbout":    {"Import a profile from another device using its QR image or copied data and transfer code.", "Импортируй профиль с другого устройства по QR-изображению или скопированным данным и коду переноса."},
		"profileListening": {"Listening overview", "Обзор прослушиваний"},
		"profilePlays":     {"Plays on this device", "Прослушиваний на устройстве"}, "profileTracks": {"Tracks played", "Прослушано треков"},
		"topArtists": {"Top artists", "Частые исполнители"}, "topGenres": {"Top genres", "Частые жанры"},
		"waveOnline":   {"Artist names are used to find tracks on Zaycev.net.", "Для поиска треков имена исполнителей передаются в Zaycev.net."},
		"noArtistInfo": {"Artist information was not found", "Информация об исполнителе не найдена"},
		"on":           {"On", "Вкл."}, "off": {"Off", "Выкл."}, "en": {"English", "English"}, "ru": {"Русский", "Русский"},
		"animations": {"Animations", "Анимации"}, "systemMotion": {"System", "Система"},
		"dark-lime": {"Lime", "Лайм"}, "dark-ocean": {"Ocean", "Океан"}, "dark-violet": {"Violet", "Фиолетовый"}, "dark-amber": {"Amber", "Янтарь"},
		"outputs": {"Audio output", "Устройство вывода"}, "systemOutput": {"System default", "По умолчанию в системе"}, "change": {"Change", "Изменить"}, "refresh": {"Refresh", "Обновить"},
		"editQuery": {"Edit search", "Изменить запрос"}, "editShort": {"Edit", "Изменить"}, "findLyrics": {"Find lyrics", "Найти текст"}, "titleField": {"Track title", "Название трека"}, "artistField": {"Artist", "Исполнитель"}, "copyQR": {"Copy QR data", "Скопировать данные QR"},
		"cancel":       {"Cancel", "Отмена"},
		"open":         {"Open", "Открыть"},
		"quickActions": {"Mini player controls", "Кнопки мини-плеера"},
		"like":         {"Like", "Нравится"}, "open-app": {"Open player", "Открыть плеер"},
		"previous": {"Previous track", "Предыдущий трек"}, "next": {"Next track", "Следующий трек"},
		"shuffle":             {"Shuffle", "Перемешивание"},
		"searchFailed":        {"Online sources are unavailable. Try again later.", "Онлайн-источники недоступны. Попробуйте позже."},
		"languageStats":       {"Listening languages", "Языки прослушиваний"},
		"noStats":             {"No listening statistics yet", "Статистики прослушиваний пока нет"},
		"playAll":             {"Play all", "Слушать всё"},
		"trackCount":          {"Tracks: %d", "Треков: %d"},
		"transferQR":          {"Transfer QR", "QR переноса"},
		"wiki":                {"Wikipedia", "Википедия"},
		"playCompactWave":     {"Play wave", "Запустить волну"},
		"qrCopied":            {"QR data copied", "Данные QR скопированы"},
		"addMusicFirst":       {"Add a music folder or search for a track first.", "Сначала добавь папку с музыкой или найди трек."},
		"operationFailed":     {"The operation failed. See the log for details.", "Не удалось выполнить действие. Подробности в журнале."},
		"audioUnavailable":    {"Audio output is unavailable. See the log for details.", "Аудиовыход недоступен. Подробности в журнале."},
		"invalidTransfer":     {"Could not import the profile. Check the QR data and transfer code.", "Не удалось импортировать профиль. Проверь данные QR и код переноса."},
		"saveQRImage":         {"Save QR image", "Сохранить QR"},
		"importQRImage":       {"Import QR image", "Загрузить QR"},
		"pasteTransfer":       {"Paste transfer data", "Вставить данные"},
		"qrHelp":              {"Use the code on the receiving device to unlock the profile.", "Для открытия профиля на другом устройстве нужен этот код."},
		"qrSaved":             {"QR image saved", "Изображение QR сохранено"},
		"qrImageInvalid":      {"No supported Caolis QR found in the image.", "На изображении не найден QR переноса Caolis."},
		"changelog":           {"What's new", "Что нового"},
		"version":             {"Version", "Версия"},
		"updates":             {"Updates", "Обновления"},
		"checkUpdates":        {"Check now", "Проверить"},
		"updateAvailable":     {"Update available", "Доступно обновление"},
		"upToDate":            {"You're up to date", "Установлена последняя версия"},
		"updateUnavailable":   {"Update check unavailable", "Не удалось проверить обновления"},
		"openRelease":         {"Open release", "Открыть релиз"},
		"installUpdate":       {"Install update", "Установить обновление"},
		"downloadingUpdate":   {"Downloading update…", "Загрузка обновления…"},
		"installUpdateFailed": {"Update failed. Try again or open the release.", "Не удалось обновить. Повтори попытку или открой релиз."},
		"trayMini":            {"Mini player", "Мини-плеер"},
		"trayToggle":          {"Play / pause", "Воспроизведение / пауза"},
		"trayNext":            {"Next track", "Следующий трек"},
		"trayExit":            {"Exit", "Выход"},
	} {
		words[k] = v
	}
}

func tr(key, lang string) string {
	p, ok := words[key]
	if !ok {
		return key
	}
	if lang == "ru" {
		return p[1]
	}
	return p[0]
}

func nextAnimationMode(mode string) string {
	switch mode {
	case "on":
		return "off"
	case "off":
		return "system"
	default:
		return "on"
	}
}
func clockText(t float64) string {
	if t < 0 || math.IsNaN(t) || math.IsInf(t, 0) {
		t = 0
	}
	return fmt.Sprintf("%d:%02d", int(t)/60, int(t)%60)
}

// Windows may deliver several wheel notches in one message.
func wheelScrollStep(delta int, pixels bool) int {
	notches := max(1, max(delta, -delta)/120)
	if pixels {
		return 72 * notches
	}
	return 3 * notches
}

func likeIcon(liked bool) string {
	if liked {
		return "favorite"
	}
	return "favorite_border"
}

func dislikeIcon(disliked bool) string {
	if disliked {
		return "thumb_down"
	}
	return "thumb_down_off_alt"
}

func buildScene(v view, w, h int) scene {
	s := scene{width: w, height: h, volume: v.volume}
	if w < 100 || h < 100 {
		return s
	}
	t := func(k string) string { return tr(k, v.lang) }
	s.panel(rect{0, 0, w, h}, "bg", 0)
	if v.page == "mini" {
		s.panel(rect{0, 0, w, h}, "surface", 18)
		if v.hasCurrent {
			s.add(element{kind: "art", box: rect{18, 20, 64, 64}, text: v.current.ID, background: "surface2", radius: 12})
			s.label(rect{94, 20, w - 140, 30}, domain.TrackSearchTitle(v.current.Title), "text", 17, true, false)
			artist := v.current.Artist
			if v.loading {
				artist = t("loading")
			}
			s.label(rect{94, 50, w - 140, 28}, artist, "muted", 13, false, false)
		}
		s.flatButton(rect{w - 43, 16, 28, 32}, "close", "close-mini", false)
		type control struct{ icon, action string }
		controls := []control{{"skip_previous", "previous"}, {playIcon(v.playing, v.loading), "toggle"}, {"skip_next", "next"}}
		quick := map[string]control{
			"like": {likeIcon(v.current.Liked), "like-current"}, "queue": {"queue_music", "queue"},
			"open-app": {"open_in_full", "full"}, "settings": {"settings", "settings"},
			"shuffle": {"shuffle", "shuffle"},
		}
		for _, key := range v.quickActions {
			if c, ok := quick[key]; ok {
				controls = append(controls, c)
			}
		}
		cell := max(1, (w-28)/len(controls))
		size := min(36, cell-3)
		start := (w - cell*len(controls)) / 2
		for i, c := range controls {
			r := rect{start + i*cell + (cell-size)/2, 99, size, size}
			s.button(r, "", c.icon, c.action, c.action == "toggle" || c.action == "like-current" && v.current.Liked)
		}
		addSeek(&s, v, rect{20, 150, w - 40, 18})
		return s
	}
	if v.page == "intro" {
		r := rect{(w - min(w-60, 580)) / 2, (h - 300) / 2, min(w-60, 580), 300}
		s.panel(r, "surface", 24)
		i := min(3, max(1, v.intro))
		s.label(rect{r.X + 30, r.Y + 22, r.W - 60, 30}, fmt.Sprintf("CAOLIS  ·  0%d / 03", i), "accent", 13, true, false)
		s.label(rect{r.X + 30, r.Y + 65, r.W - 60, 48}, t(fmt.Sprintf("intro%d", i)), "text", 25, true, false)
		s.label(rect{r.X + 30, r.Y + 118, r.W - 60, 50}, t(fmt.Sprintf("introSub%d", i)), "muted", 16, false, false)
		s.button(rect{r.X + 30, r.Y + 230, 110, 40}, t("skip"), "", "intro-skip", false)
		s.button(rect{r.X + r.W - 155, r.Y + 230, 125, 40}, t(map[bool]string{true: "finish", false: "next"}[i == 3]), "", "intro-next", true)
		return s
	}
	if v.page == "lyrics" {
		base := v
		base.page = v.overlayPage
		if base.page == "" || base.page == "lyrics" {
			base.page = "home"
		}
		base.scroll = v.overlayScroll
		base.lyricsOpen = true
		drawer := lyricsDrawerBounds(w, h)
		base.narrowPane = drawer.X < 760
		s = buildScene(base, drawer.X, h)
		// Keep the window coordinates while the base content occupies its own pane.
		clipSceneToWidth(&s, drawer.X)
		s.width = w
		s.baseMaxScroll, s.basePixelScroll, s.baseScrollArea = s.maxScroll, s.pixelScroll, s.scrollArea
		s.drawerStart = len(s.items)
		s.drawerBounds = drawer
		s.maxScroll = 0
		s.pixelScroll = false
		r := drawer
		s.scrollArea = rect{r.X + 20, 120, r.W - 40, max(1, h-194)}
		s.panel(r, "surface", 0)
		s.panel(rect{r.X, 0, 1, h}, "surface3", 0)
		// Capture clicks on the panel before adding its controls.
		s.add(element{kind: "target", box: r, action: "lyrics-panel"})
		s.label(rect{r.X + 20, 16, r.W - 76, 36}, t("lyrics"), "text", 23, true, false)
		s.flatButton(rect{r.X + r.W - 48, 16, 32, 36}, "close", "back", false)
		s.add(element{kind: "text", box: rect{r.X + 20, 54, r.W - 40, 30}, text: v.lyricTitle, color: "text", size: 17, bold: true})
		s.label(rect{r.X + 20, 84, r.W - 40, 24}, v.lyricArtist, "muted", 14, false, false)
		s.panel(rect{r.X + 20, 112, r.W - 40, 1}, "surface3", 0)
		rows, starts := v.wrappedLyrics, v.lyricStarts
		if !v.lyricsWrapped {
			rows, starts = wrapLyrics(v.lyricLines, r.W-40, 16)
		}
		s.lyricRows = starts
		visible := max(1, s.scrollArea.H/34)
		s.maxScroll = max(0, len(rows)-visible)
		start := min(max(0, v.scroll), s.maxScroll)
		if v.lyricLoading || len(v.lyricLines) == 0 {
			msg := t("noLyrics")
			if v.lyricLoading {
				msg = t("loading")
			}
			s.add(element{kind: "text", box: rect{r.X + 20, 126, r.W - 40, 48}, text: msg, color: "muted", size: 16, wrap: true})
		} else {
			active := activeLyricIndex(v.lyricLines, v.position)
			for i := start; i < min(len(rows), start+visible); i++ {
				line := rows[i]
				e := element{kind: "text", box: rect{r.X + 20, 122 + (i-start)*34, r.W - 40, 32}, text: line.text, color: "muted", size: 16}
				if v.lyricLines[line.source].at >= 0 {
					if v.lyricFollows {
						e = timedLyricElement(e, i, rows, starts, v.lyricLines, v.duration)
						e.color = lyricDistanceColor(line.source, active)
					}
					e.action = fmt.Sprintf("lyric-seek:%d", line.source)
				}
				s.add(e)
			}
		}
		s.panel(rect{r.X + 20, h - 64, r.W - 40, 1}, "surface3", 0)
		buttonW, buttonText := 184, t("editQuery")
		if r.W < 340 {
			buttonW, buttonText = 126, t("editShort")
		}
		s.label(rect{r.X + 20, h - 54, max(0, r.W-buttonW-48), 34}, v.lyricSource, "muted", 12, false, false)
		s.button(rect{r.X + r.W - buttonW - 20, h - 54, buttonW, 36}, buttonText, "edit", "edit-lyrics", false)
		return s
	}
	if v.page == "full" || v.page == "qr" {
		s.flatButton(rect{22, 22, 44, 44}, "arrow_back", "back", false)
		title := t("now")
		if v.page == "full" && v.loading {
			title = t("loading")
		}
		if v.page == "qr" || v.page == "import" || v.page == "profile-edit" {
			title = t("profile")
		}
		s.label(rect{80, 22, w - 160, 44}, title, "accent", 13, false, true)
		if v.page == "full" {
			if w < 620 {
				addCompactFullPlayer(&s, v, w, h)
				return s
			}
			s.flatButton(rect{w - 92, 22, 38, 44}, dislikeIcon(v.current.Disliked), "dislike-current", v.current.Disliked)
			s.flatButton(rect{w - 48, 22, 38, 44}, likeIcon(v.current.Liked), "like-current", v.current.Liked)
			gap := min(70, max(36, w/20))
			aw := min(440, min((w-120-gap)/2, h-150))
			rw := min(480, w-aw-gap-80)
			x := (w - aw - gap - rw) / 2
			y := max(78, (h+52-aw)/2)
			if v.hasCurrent {
				s.add(element{kind: "art", box: rect{x, y, aw, aw}, text: v.current.ID, background: "surface2", radius: 22})
			} else {
				s.panel(rect{x, y, aw, aw}, "surface2", 22)
			}
			rx := x + aw + gap
			if h < 520 {
				fontSize := 22
				lines := titleLineCount(domain.TrackSearchTitle(v.current.Title), rw, fontSize)
				titleH := min(lines*31+6, max(24, h-270))
				metadataH := 0
				if v.hasCurrent {
					metadataH = titleH + 26
				}
				total := 30 + metadataH + 40 + 52 + 18
				ry := max(76, (h+52-total)/2)
				s.add(element{kind: "wave", box: rect{rx, ry, rw, 24}, text: "player", color: "accent"})
				ry += 30
				if v.hasCurrent {
					s.add(element{kind: "text", box: rect{rx, ry, rw, titleH}, text: domain.TrackSearchTitle(v.current.Title), color: "text", size: fontSize, bold: true, wrap: true})
					ry += titleH
					addArtistLinks(&s, v.current, rect{rx, ry, rw, 22}, 14)
					ry += 26
				}
				if !v.lyricsOpen {
					s.button(rect{rx + (rw-140)/2, ry, 140, 32}, t("lyrics"), "lyrics", "lyrics", false)
					ry += 40
				}
				cx := rx + rw/2
				s.flatButton(rect{cx - 78, ry + 2, 36, 40}, "skip_previous", "previous", false)
				s.button(rect{cx - 22, ry, 44, 44}, "", playIcon(v.playing, v.loading), "toggle", true)
				s.flatButton(rect{cx + 42, ry + 2, 36, 40}, "skip_next", "next", false)
				ry += 52
				addTimedSeek(&s, v, rect{rx, ry, rw, 18})
				return s
			}
			fontSize := 42
			if rw < 350 {
				fontSize = 32
			}
			if h < 520 {
				fontSize = min(fontSize, 28)
			}
			lines := titleLineCount(domain.TrackSearchTitle(v.current.Title), rw, fontSize)
			titleH := min(max(1, lines)*(fontSize*14/10)+8, max(1, h-332))
			total := 36 + 20 + titleH + 24 + 14 + 42 + 12 + 60 + 12 + 26
			ry := min(max(76, (h+52-total)/2), max(76, h-12-(56+titleH+38+54+76+20)))
			s.add(element{kind: "wave", box: rect{rx, ry, rw, 36}, text: "player", color: "accent"})
			ry += 56
			if v.hasCurrent {
				s.add(element{kind: "text", box: rect{rx, ry + 3, rw, titleH - 3}, text: domain.TrackSearchTitle(v.current.Title), color: "text", size: fontSize, bold: true, wrap: true})
				ry += titleH
				addArtistLinks(&s, v.current, rect{rx, ry, rw, 26}, 15)
				ry += 38
			}
			if !v.lyricsOpen {
				s.button(rect{rx + (rw-145)/2, ry, 145, 42}, t("lyrics"), "lyrics", "lyrics", false)
				ry += 54
			}
			cx := rx + rw/2
			s.flatButton(rect{cx - 100, ry + 8, 42, 44}, "skip_previous", "previous", false)
			s.button(rect{cx - 32, ry, 64, 64}, "", playIcon(v.playing, v.loading), "toggle", true)
			s.flatButton(rect{cx + 58, ry + 8, 42, 44}, "skip_next", "next", false)
			ry += 76
			addTimedSeek(&s, v, rect{rx, ry, rw, 20})
			return s
		}
		if v.page == "qr" {
			s.label(rect{40, 72, w - 80, 28}, t("code")+": "+v.qr, "accent", 20, true, true)
			s.label(rect{40, 101, w - 80, 22}, t("qrHelp"), "muted", 13, false, true)
			qrSize := min(480, min(w-80, h-190))
			s.add(element{kind: "qr", box: rect{(w - qrSize) / 2, 126, qrSize, qrSize}, text: t("qrRenderFailed"), background: "surface2", radius: 12})
			buttonY := 132 + qrSize
			s.button(rect{w/2 - 166, buttonY, 160, 36}, t("saveQRImage"), "download", "save-qr", true)
			s.button(rect{w/2 + 6, buttonY, 160, 36}, t("copyQR"), "content_copy", "copy-qr", false)
			if v.notice != "" {
				s.label(rect{40, buttonY + 38, w - 80, 20}, v.notice, "muted", 13, false, true)
			}
		}
		return s
	}
	margin := 14
	side := min(252, max(188, w/5))
	if v.narrowPane {
		side = 64
	}
	bottom := 82
	bodyBottom := h - bottom - 24
	if !v.hasCurrent {
		bodyBottom = h - 14
	}
	s.panel(rect{margin, 14, side, bodyBottom - 20}, "surface", 24)
	logoX := margin + 16
	if v.narrowPane {
		logoX = margin + (side-42)/2
	}
	s.add(element{kind: "logo", box: rect{logoX, 31, 42, 42}, text: "logo", background: "surface2", radius: 12})
	if !v.narrowPane {
		s.label(rect{margin + 68, 30, side - 80, 24}, "Caolis", "text", 19, true, false)
		s.label(rect{margin + 68, 54, side - 80, 18}, t("personal"), "muted", 10, false, false)
	}
	compact := h < 560 || v.narrowPane
	if !v.narrowPane && (!compact || bodyBottom >= 365) {
		s.label(rect{margin + 18, 91, side - 36, 22}, t("collection"), "muted", 11, true, false)
	}
	navTop, navStep, navH := 119, 43, 38
	if compact && bodyBottom < 365 {
		navTop = 80
		navStep = max(18, min(32, (bodyBottom-160)/5))
		navH = min(30, navStep-2)
	} else if bodyBottom < 430 {
		navTop = 109
		navStep = max(24, min(43, (bodyBottom-211)/5))
		navH = min(38, navStep-2)
	}
	for i, key := range []string{"home", "search", "wave", "liked", "library"} {
		icons := []string{"home", "search", "graphic_eq", "favorite_border", "library_music"}
		r := rect{margin + 14, navTop + i*navStep, side - 28, navH}
		if v.page == key {
			s.panel(r, "selected", 18)
		}
		s.add(element{kind: "icon", box: rect{r.X + 10, r.Y + (r.H-22)/2, 22, 22}, text: icons[i], color: "muted", size: 21})
		if !v.narrowPane {
			s.label(rect{r.X + 42, r.Y, r.W - 48, r.H}, t(key), map[bool]string{true: "accent", false: "text"}[v.page == key], 15, false, false)
		}
		s.add(element{kind: "target", box: r, action: "page:" + key})
	}
	for i, key := range []string{"settings", "folder"} {
		r := rect{margin + 14, bodyBottom - 100 + i*40, side - 28, 36}
		if compact && bodyBottom < 365 {
			r.Y, r.H = bodyBottom-68+i*32, 30
		}
		s.add(element{kind: "icon", box: rect{r.X + 10, r.Y + (r.H-22)/2, 22, 22}, text: []string{"settings", "create_new_folder"}[i], color: "muted", size: 20})
		if !v.narrowPane {
			s.label(rect{r.X + 42, r.Y, r.W - 44, r.H}, t(key), "text", 14, false, false)
		}
		s.add(element{kind: "target", box: r, action: key})
	}
	x := margin + side + 12
	ww := w - x - margin
	s.panel(rect{x, 14, ww, bodyBottom - 20}, "surface", 24)
	s.panel(rect{x + 26, 31, min(440, ww-180), 46}, "surface2", 23)
	s.add(element{kind: "icon", box: rect{x + 42, 43, 22, 22}, text: "search", color: "muted", size: 20})
	// A single-line Windows EDIT aligns its text to the top of its bounds.
	// Center the control's text line inside the painted search pill.
	s.search = rect{x + 72, 41, min(374, ww-246), 26}
	s.add(element{kind: "target", box: rect{x + 26, 31, min(440, ww-180), 46}, action: "focus-search"})
	for i, a := range []struct{ icon, action string }{{"picture_in_picture_alt", "mini"}, {"settings", "settings"}, {"account_circle", "profile"}} {
		s.button(rect{x + ww - 148 + i*45, 33, 38, 38}, "", a.icon, a.action, false)
	}
	content := rect{x + 32, 100, ww - 64, bodyBottom - 114}
	if compact {
		content.Y = 84
		content.H = bodyBottom - 98
	}
	if v.hasCurrent {
		addBottomPlayer(&s, v, w, h, bottom)
	}
	if content.W < 100 || content.H < 20 {
		return s
	}
	// The toolbar, navigation and player stay fixed. Everything added after
	// this point belongs to the scrolling page on track-list screens.
	pageStart := len(s.items)
	pageTitle := map[string]string{"home": "homeTitle", "search": "searchTitle", "wave": "wave", "liked": "liked", "library": "library", "settings": "settings", "queue": "queue", "profile": "profile", "artist": "artist", "outputs": "outputs", "themes": "theme", "languages": "language", "quick-actions": "quickActions", "statistics": "statistics", "why": "why", "changelog": "changelog", "updates": "updates"}[v.page]
	if pageTitle == "" {
		pageTitle = "homeTitle"
	}
	title := t(pageTitle)
	if v.page == "artist" {
		title = v.artist
	}
	titleSize := 38
	if content.W < 560 {
		titleSize = 25
	}
	headerH := 52
	if compact {
		titleSize = min(titleSize, 26)
		headerH = 34
	}
	titleBox := rect{content.X, content.Y, content.W, headerH}
	if contains([]string{"themes", "languages", "quick-actions", "outputs", "artist", "profile", "queue", "statistics", "why", "changelog", "updates"}, v.page) {
		s.flatButton(rect{content.X, content.Y + (headerH-34)/2, 34, 34}, "arrow_back", "back", false)
		titleBox.X += 42
		titleBox.W -= 42
	}
	s.label(titleBox, title, "text", titleSize, true, false)
	sub := map[string]string{"home": t("homeSub"), "search": t("searchSub"), "wave": t("forYouSub")}[v.page]
	if v.page == "search" && v.query != "" && len(v.tracks) > 0 {
		sub += " · " + fmt.Sprintf(t("trackCount"), len(v.tracks))
	}
	if v.page == "search" && v.searching {
		sub += " · " + t("searching")
	}
	if v.scanning && contains([]string{"home", "library", "wave"}, v.page) {
		if sub != "" {
			sub += " · "
		}
		sub += t("scan")
	}
	if v.page == "queue" {
		sub = fmt.Sprintf(t("trackCount"), len(v.tracks))
	}
	if v.page == "wave" {
		sub = t("waveOnline")
	}
	if v.notice != "" && contains([]string{"settings", "themes", "languages", "quick-actions", "outputs"}, v.page) {
		sub = v.notice
	}
	cy := content.Y + 92
	if compact {
		cy = content.Y + 38
		if sub != "" && content.H >= 220 {
			s.label(rect{content.X, content.Y + 34, content.W, 20}, sub, "muted", 13, false, false)
			cy += 18
		}
	} else {
		s.label(rect{content.X, content.Y + 55, content.W, 25}, sub, "muted", 15, false, false)
	}
	if v.page == "updates" {
		s.label(rect{content.X, cy, content.W, 24}, t("version")+" "+v.appVersion, "text", 16, true, false)
		status := v.updateStatus
		if v.updateBusy {
			status = t("loading")
		}
		s.label(rect{content.X, cy + 26, content.W, 24}, status, "muted", 14, false, false)
		s.button(rect{content.X, cy + 54, 135, 34}, t("checkUpdates"), "refresh", "check-updates", false)
		if v.updateAvailable {
			if v.updateInstallable && !v.updateBusy {
				s.button(rect{content.X + 143, cy + 54, 195, 34}, t("installUpdate"), "download", "install-update", true)
			} else if !v.updateInstallable {
				s.button(rect{content.X + 143, cy + 54, 155, 34}, t("openRelease"), "open_in_new", "open-release", true)
			}
		}
		cy += 98
	}
	if contains([]string{"statistics", "why", "changelog", "updates"}, v.page) {
		start := len(s.items)
		y := cy
		for _, line := range v.infoLines {
			rows, _ := wrapLyrics([]lyricLine{{text: line}}, content.W-28, 15)
			rowH := max(46, len(rows)*20+12)
			r := rect{content.X, y, content.W, rowH}
			s.panel(r, "surface2", 12)
			s.add(element{kind: "text", box: rect{r.X + 14, r.Y + 5, r.W - 28, r.H - 10}, text: line, color: "text", size: 15, wrap: true})
			y += rowH + 6
		}
		s.maxScroll = max(0, y-(content.Y+content.H))
		finishScrollingPage(&s, start, rect{content.X, cy, content.W, max(1, content.Y+content.H-cy)}, min(max(0, v.scroll), s.maxScroll))
		return s
	}
	if v.page == "home" || v.page == "wave" {
		if v.page == "home" {
			if compact {
				hero := rect{content.X, cy, content.W, 64}
				s.panel(hero, "hero", 16)
				bw := min(184, hero.W/2)
				s.label(rect{hero.X + 12, hero.Y + 4, hero.W - bw - 32, 20}, t("wave"), "accent", 12, false, false)
				s.add(element{kind: "wave", box: rect{hero.X + 12, hero.Y + 25, hero.W - bw - 32, 30}, color: "accent"})
				s.button(rect{hero.X + hero.W - bw - 10, hero.Y + 15, bw, 34}, t("playCompactWave"), "play_arrow", "play-wave", true)
				cy += 72
			} else {
				heroH := min(240, max(124, content.Y+content.H-cy-16-32-70))
				hero := rect{content.X, cy, content.W, heroH}
				s.panel(hero, "hero", 24)
				if heroH < 220 || hero.W < 560 {
					s.label(rect{hero.X + 16, hero.Y + 8, hero.W - 32, 18}, t("wave"), "accent", 12, false, false)
					s.add(element{kind: "text", box: rect{hero.X + 16, hero.Y + 28, hero.W - 32, 42}, text: t("waveTitle"), color: "text", size: 18, bold: true, wrap: true})
					s.add(element{kind: "wave", box: rect{hero.X + 16, hero.Y + 72, hero.W - 32, min(24, hero.H-114)}, color: "accent"})
					bw := min(205, (hero.W-42)*3/5)
					s.button(rect{hero.X + 16, hero.Y + hero.H - 38, bw, 30}, t("playWave"), "play_arrow", "play-wave", true)
					s.button(rect{hero.X + 24 + bw, hero.Y + hero.H - 38, min(125, hero.W-bw-40), 30}, t("now"), "", "full", false)
				} else {
					s.label(rect{hero.X + 28, hero.Y + 20, hero.W - 56, 22}, t("wave"), "accent", 14, false, false)
					s.label(rect{hero.X + 28, hero.Y + 48, hero.W - 56, 42}, t("waveTitle"), "text", 26, true, false)
					s.add(element{kind: "wave", box: rect{hero.X + 28, hero.Y + 96, hero.W - 56, 66}, color: "accent"})
					s.button(rect{hero.X + 28, hero.Y + 180, 220, 40}, t("playWave"), "play_arrow", "play-wave", true)
					s.button(rect{hero.X + 260, hero.Y + 180, 130, 40}, t("now"), "", "full", false)
				}
				cy += heroH + 16
			}
		}
		if !compact || content.H >= 240 {
			s.label(rect{content.X, cy, content.W, 28}, t("forYou"), "text", 22, true, false)
			cy += 32
		}
	}
	if v.page == "settings" {
		on := func(b bool) string {
			if b {
				return "on"
			}
			return "off"
		}
		motion := v.animations
		if motion == "" {
			motion = "on"
		} else if motion == "system" {
			motion = "systemMotion"
		}
		settings := []struct{ key, action, value string }{{"theme", "theme", v.theme}, {"language", "language", v.lang}, {"outputs", "outputs", "change"}, {"quickActions", "quick-actions", "change"}, {"recommend", "toggle-recommend", on(v.recommend)}, {"autoplay", "toggle-autoplay", on(v.autoplay)}, {"animations", "cycle-animations", motion}, {"updates", "page:updates", "open"}, {"changelog", "page:changelog", "open"}, {"volume", "volume", ""}}
		visible := max(1, (content.Y+content.H-cy)/58)
		s.maxScroll = max(0, len(settings)-visible)
		offset := min(max(v.scroll, 0), s.maxScroll)
		addScrollIndicator(&s, rect{content.X + content.W + 6, cy, 4, content.Y + content.H - cy}, offset, s.maxScroll, visible)
		for i := offset; i < min(len(settings), offset+visible); i++ {
			z := settings[i]
			r := rect{content.X, cy + (i-offset)*58, content.W, 50}
			s.panel(r, "surface2", 14)
			s.label(rect{r.X + 16, r.Y, r.W - 150, r.H}, t(z.key), "text", 16, false, false)
			if z.key == "volume" {
				addSlider(&s, rect{r.X + 125, r.Y + 15, r.W - 150, 20}, v.volume, "volume")
				continue
			}
			s.add(element{kind: "target", box: r, action: z.action})
			s.button(rect{r.X + r.W - 130, r.Y + 7, 118, 36}, t(z.value), "", z.action, false)
		}
		return s
	}
	if v.page == "themes" || v.page == "languages" || v.page == "quick-actions" {
		options := map[string][]string{
			"themes":        {"dark-lime", "dark-ocean", "dark-violet", "dark-amber"},
			"languages":     {"en", "ru"},
			"quick-actions": {"like", "queue", "open-app", "settings", "shuffle"},
		}[v.page]
		visible := max(1, (content.Y+content.H-cy)/52)
		s.maxScroll = max(0, len(options)-visible)
		offset := min(max(v.scroll, 0), s.maxScroll)
		addScrollIndicator(&s, rect{content.X + content.W + 6, cy, 4, content.Y + content.H - cy}, offset, s.maxScroll, visible)
		for i := offset; i < min(len(options), offset+visible); i++ {
			key := options[i]
			r := rect{content.X, cy + (i-offset)*52, content.W, 44}
			s.panel(r, "surface2", 14)
			s.label(rect{r.X + 16, r.Y, r.W - 130, r.H}, t(key), "text", 16, false, false)
			action, selected := "choice:"+key, key == v.theme || key == v.lang
			if v.page == "quick-actions" {
				action, selected = "quick:"+key, contains(v.quickActions, key)
			}
			if selected {
				s.panel(rect{r.X, r.Y + 7, 3, r.H - 14}, "accent", 2)
			}
			s.add(element{kind: "target", box: r, action: action})
			s.button(rect{r.X + r.W - 108, r.Y + 5, 96, 34}, t(map[bool]string{true: "on", false: "off"}[selected]), "", action, selected)
		}
		return s
	}
	if v.page == "outputs" {
		if v.outputStatus != "" {
			s.label(rect{content.X, cy, content.W, 24}, v.outputStatus, "muted", 14, false, false)
			cy += 28
		}
		ds := append([]outputDevice{{ID: "", Name: t("systemOutput")}}, v.outputs...)
		visible := max(1, (content.Y+content.H-cy-48)/52)
		s.maxScroll = max(0, len(ds)-visible)
		offset := min(max(v.scroll, 0), s.maxScroll)
		addScrollIndicator(&s, rect{content.X + content.W + 6, cy, 4, max(0, content.Y+content.H-cy-48)}, offset, s.maxScroll, visible)
		for i := offset; i < min(len(ds), offset+visible); i++ {
			d := ds[i]
			r := rect{content.X, cy + (i-offset)*52, content.W, 44}
			s.panel(r, "surface2", 14)
			s.label(rect{r.X + 16, r.Y, r.W - 32, r.H}, d.Name, "text", 16, false, false)
			s.add(element{kind: "target", box: r, action: "output-select:" + d.ID})
			if d.ID == v.selectedOutput {
				s.panel(rect{r.X, r.Y + 7, 3, r.H - 14}, "accent", 2)
			}
		}
		s.button(rect{content.X, cy + min(len(ds), visible)*52 + 4, 120, 38}, t("refresh"), "refresh", "output-refresh", false)
		return s
	}
	if v.page == "profile" {
		end := addProfilePage(&s, v, rect{content.X, cy, content.W, 0})
		s.maxScroll = max(0, end+12-(content.Y+content.H))
		finishScrollingPage(&s, pageStart, content, min(max(0, v.scroll), s.maxScroll))
		return s
	}
	if v.page == "artist" {
		if h < 480 {
			s.panel(rect{content.X, cy, content.W, 50}, "surface2", 12)
			s.add(element{kind: "art", box: rect{content.X + 7, cy + 7, 36, 36}, text: "artist:" + v.artist, background: "surface3", radius: 7})
			linkW := 0
			if v.artistURL != "" {
				linkW = 100
				s.button(rect{content.X + content.W - 106, cy + 9, 100, 32}, t("wiki"), "", "artist-link", false)
			}
			s.label(rect{content.X + 50, cy + 8, max(1, content.W-58-linkW), 34}, v.artistSummary, "muted", 13, false, false)
			cy += 54
		} else {
			cardH := 96
			if h >= 680 {
				cardH = 112
			}
			artSize := cardH - 20
			textX := content.X + artSize + 24
			textW := content.X + content.W - textX - 12
			s.panel(rect{content.X, cy, content.W, cardH}, "surface2", 16)
			s.add(element{kind: "art", box: rect{content.X + 10, cy + 10, artSize, artSize}, text: "artist:" + v.artist, background: "surface3", radius: 12})
			s.add(element{kind: "text", box: rect{textX, cy + 9, textW, cardH - 49}, text: v.artistSummary, color: "text", size: 15, wrap: true})
			if v.artistURL != "" {
				s.button(rect{textX, cy + cardH - 36, min(260, textW), 30}, t("openWiki"), "", "artist-link", false)
			}
			cy += cardH + 14
		}
		if len(v.tracks) > 0 {
			bh := 38
			if compact {
				bh = 30
			}
			s.button(rect{content.X, cy, 150, bh}, t("playAll"), "play_arrow", "play-artist", true)
			count := fmt.Sprintf(t("trackCount"), len(v.tracks))
			if v.artistLoading {
				count += " · " + t("loading")
			}
			s.label(rect{content.X + 166, cy, max(0, content.W-166), bh}, count, "muted", 14, false, false)
			cy += bh + 6
		}
	}
	busy := v.page == "search" && v.searching || v.page == "artist" && v.artistLoading ||
		(v.page == "home" || v.page == "wave") && v.ranking ||
		v.scanning && contains([]string{"home", "library", "wave"}, v.page)
	if busy && len(v.tracks) == 0 {
		status := t("loading")
		if v.page == "search" && v.searching {
			status = t("searching")
		}
		if v.scanning && v.page != "artist" && v.page != "search" {
			status = t("scan")
		}
		s.label(rect{content.X, cy, content.W, 26}, status, "muted", 14, false, false)
		cy += 28
	}
	if v.notice != "" {
		s.label(rect{content.X, cy, content.W, 28}, v.notice, "muted", 14, false, false)
		cy += 30
	}
	if len(v.tracks) == 0 && !busy {
		s.label(rect{content.X, cy, content.W, 40}, t("empty"), "muted", 16, false, false)
	}
	rowH, rowSize := 78, 70
	if compact {
		rowH, rowSize = 62, 56
	}
	// Measure the entire page, including its heading and artist/hero cards.
	// Only construct rows near the viewport, even for very large libraries.
	end := cy
	for _, e := range s.items[pageStart:] {
		end = max(end, e.box.Y+e.box.H)
	}
	if len(v.tracks) > 0 {
		end = max(end, cy+(len(v.tracks)-1)*rowH+rowSize)
	}
	s.maxScroll = max(0, end+12-(content.Y+content.H))
	offset := min(max(0, v.scroll), s.maxScroll)
	first := max(0, (content.Y+offset-cy)/rowH)
	last := min(len(v.tracks), max(0, (content.Y+content.H+offset-cy+rowH-1)/rowH))
	for i := first; i < last; i++ {
		z := v.tracks[i]
		r := rect{content.X, cy + i*rowH, content.W, rowSize}
		s.add(element{kind: "row", box: r, background: "surface2", radius: 18, action: "play:" + z.ID, text: map[bool]string{true: "current", false: ""}[v.hasCurrent && z.ID == v.current.ID]})
		artSize, textX, titleY, titleH, artistY, actionY := 52, 76, 9, 27, 37, 16
		actionW, actionH, actionStart := 36, 38, r.W-184
		titleWidth := r.W - textX - 194
		artistLimit := r.W - 194
		if compact {
			artSize, textX, titleY, titleH, artistY, actionY = 42, 62, 3, 24, 29, 27
			actionW, actionH, actionStart = 28, 28, r.W-136
			titleWidth, artistLimit = r.W-textX-12, r.W-142
		}
		if v.page == "wave" {
			step := 44
			if compact {
				step = 34
			}
			actionStart -= step
			artistLimit -= step
			if !compact {
				titleWidth -= step
			}
		}
		s.add(element{kind: "art", box: rect{r.X + 9, r.Y + (r.H-artSize)/2, artSize, artSize}, text: z.ID, background: "surface3", radius: 10})
		s.label(rect{r.X + textX, r.Y + titleY, max(0, titleWidth), titleH}, domain.TrackSearchTitle(z.Title), "text", 16, true, false)
		addArtistLinks(&s, z, rect{r.X + textX, r.Y + artistY, max(0, artistLimit-textX), 23}, 13)
		actionStep := 44
		if compact {
			actionStep = 34
		}
		s.flatButton(rect{r.X + actionStart, r.Y + actionY, actionW, actionH}, "lyrics", "lyrics-for:"+z.ID, false)
		s.flatButton(rect{r.X + actionStart + actionStep, r.Y + actionY, actionW, actionH}, likeIcon(z.Liked), "like:"+z.ID, z.Liked)
		s.flatButton(rect{r.X + actionStart + 2*actionStep, r.Y + actionY, actionW, actionH}, dislikeIcon(z.Disliked), "dislike:"+z.ID, z.Disliked)
		icon := "play_arrow"
		if z.Path == "" && z.StreamURL == "" {
			icon = "open_in_new"
		}
		s.flatButton(rect{r.X + actionStart + 3*actionStep, r.Y + actionY, actionW, actionH}, icon, "play:"+z.ID, true)
		if v.page == "wave" {
			s.flatButton(rect{r.X + actionStart + 4*actionStep, r.Y + actionY, actionW, actionH}, "info_outline", "why:"+z.ID, false)
		}
	}
	finishScrollingPage(&s, pageStart, content, offset)
	if v.page == "intro" { /* intro is rendered as an overlay by the controller */
	}
	return s
}

func finishScrollingPage(s *scene, start int, viewport rect, offset int) {
	s.scrollArea, s.pixelScroll = viewport, true
	items := s.items[:start]
	for _, e := range s.items[start:] {
		e.box.Y -= offset
		if e.box.Y >= viewport.Y+viewport.H || e.box.Y+e.box.H <= viewport.Y {
			continue
		}
		e.clip = viewport
		items = append(items, e)
	}
	s.items = items
	if s.maxScroll == 0 {
		return
	}
	rail := rect{viewport.X + viewport.W + 6, viewport.Y, 4, viewport.H}
	s.panel(rail, "surface3", 2)
	h := min(rail.H, max(20, rail.H*rail.H/(rail.H+s.maxScroll)))
	y := rail.Y + (rail.H-h)*offset/s.maxScroll
	s.panel(rect{rail.X, y, rail.W, h}, "muted", 2)
}

func addArtistLinks(s *scene, t domain.Track, area rect, size int) {
	x := area.X
	names := domain.ArtistNames(t)
	for i, name := range names {
		available := area.X + area.W - x
		reserve := (len(names) - i - 1) * 40
		width := min(available, max(24, min(len([]rune(name))*(size+2)/2+8, available-reserve)))
		if width < 12 {
			break
		}
		s.add(element{kind: "text", box: rect{x, area.Y, width, area.H}, text: name, color: "muted", size: size, action: "artist:" + name})
		x += width
		if i < len(names)-1 {
			if x+16 >= area.X+area.W {
				break
			}
			s.label(rect{x, area.Y, 16, area.H}, "·", "muted", size, false, true)
			x += 16
		}
	}
}

func addScrollIndicator(s *scene, area rect, offset, maximum, visible int) {
	if area.H < 20 || maximum <= 0 || visible <= 0 {
		return
	}
	s.panel(area, "surface3", 2)
	height := min(area.H, max(20, area.H*visible/(visible+maximum)))
	y := area.Y + (area.H-height)*min(max(offset, 0), maximum)/maximum
	s.panel(rect{area.X, y, area.W, height}, "muted", 2)
}

func addBottomPlayer(s *scene, v view, w, h, bottom int) {
	r := rect{14, h - bottom - 12, w - 28, bottom}
	s.playerBounds, s.playerStart = r, len(s.items)
	s.panel(r, "surface2", 22)
	if v.narrowPane {
		s.add(element{kind: "art", box: rect{r.X + 10, r.Y + 10, 42, 42}, text: v.current.ID, background: "surface3", radius: 9})
		labelW := max(30, w-260)
		s.label(rect{r.X + 60, r.Y + 8, labelW, 24}, domain.TrackSearchTitle(v.current.Title), "text", 14, true, false)
		s.label(rect{r.X + 60, r.Y + 32, labelW, 20}, v.current.Artist, "muted", 12, false, false)
		s.add(element{kind: "target", box: rect{r.X + 8, r.Y + 6, 52 + labelW, 48}, action: "full"})
		s.flatButton(rect{w - 158, r.Y + 13, 30, 36}, "lyrics", "toggle-lyrics", v.lyricsOpen)
		s.flatButton(rect{w - 120, r.Y + 13, 30, 36}, "skip_previous", "previous", false)
		s.button(rect{w - 86, r.Y + 10, 38, 40}, "", playIcon(v.playing, v.loading), "toggle", true)
		s.flatButton(rect{w - 44, r.Y + 13, 30, 36}, "skip_next", "next", false)
		addSeek(s, v, rect{r.X + 16, r.Y + 59, r.W - 32, 16})
		s.playerEnd = len(s.items)
		return
	}
	s.add(element{kind: "art", box: rect{r.X + 14, r.Y + 14, 52, 52}, text: v.current.ID, background: "surface3", radius: 10})
	leftEnd := max(184, min(300, w/5+20))
	s.label(rect{r.X + 78, r.Y + 13, leftEnd - r.X - 86, 25}, domain.TrackSearchTitle(v.current.Title), "text", 15, true, false)
	artist := v.current.Artist
	if v.loading {
		artist = tr("loading", v.lang)
	}
	s.label(rect{r.X + 78, r.Y + 38, leftEnd - r.X - 86, 22}, artist, "muted", 12, false, false)
	s.add(element{kind: "target", box: rect{r.X + 12, r.Y + 10, leftEnd - r.X - 20, 58}, action: "full"})
	rightStart := w - 322
	cx := w / 2
	if cx-110 < leftEnd+4 || cx+110 > rightStart-8 {
		cx = (leftEnd + rightStart) / 2
	}
	for i, a := range []struct{ icon, action string }{{"shuffle", "shuffle"}, {"skip_previous", "previous"}, {playIcon(v.playing, v.loading), "toggle"}, {"skip_next", "next"}, {"repeat", "repeat"}} {
		s.button(rect{cx - 110 + i*44, r.Y + 8, 38, 36}, "", a.icon, a.action, i == 2)
	}
	// Keep the seek target clear of the adjacent control groups.
	seekWidth := min(420, max(100, 2*min(cx-leftEnd-8, rightStart-cx-8)))
	addTimedSeek(s, v, rect{cx - seekWidth/2, r.Y + 51, seekWidth, 20})
	s.flatButton(rect{w - 322, r.Y + 17, 38, 38}, "lyrics", "toggle-lyrics", v.lyricsOpen)
	s.flatButton(rect{w - 276, r.Y + 17, 38, 38}, "queue_music", "queue", false)
	s.flatButton(rect{w - 230, r.Y + 17, 38, 38}, "picture_in_picture_alt", "mini", false)
	s.flatButton(rect{w - 184, r.Y + 17, 38, 38}, "volume_up", "mute", false)
	addSlider(s, rect{w - 138, r.Y + 29, 100, 18}, v.volume, "volume")
	s.playerEnd = len(s.items)
}

// The full player reflows vertically when a lyrics pane reduces its width.
func addCompactFullPlayer(s *scene, v view, w, h int) {
	s.flatButton(rect{w - 92, 22, 38, 44}, dislikeIcon(v.current.Disliked), "dislike-current", v.current.Disliked)
	s.flatButton(rect{w - 48, 22, 38, 44}, likeIcon(v.current.Liked), "like-current", v.current.Liked)
	buttonH := 0
	if !v.lyricsOpen {
		buttonH = 38
	}
	art := max(64, min(300, min(w-48, h-264-buttonH)))
	total := art + 26 + 32 + 24 + buttonH + 50 + 24 + 16
	y := max(74, (h+66-total)/2)
	if v.hasCurrent {
		s.add(element{kind: "art", box: rect{(w - art) / 2, y, art, art}, text: v.current.ID, background: "surface2", radius: 16})
	} else {
		s.panel(rect{(w - art) / 2, y, art, art}, "surface2", 16)
	}
	y += art + 8
	s.add(element{kind: "wave", box: rect{24, y, w - 48, 18}, text: "player", color: "accent"})
	y += 22
	s.add(element{kind: "text", box: rect{24, y, w - 48, 30}, text: domain.TrackSearchTitle(v.current.Title), color: "text", size: 22, bold: true, center: true})
	y += 30
	s.label(rect{24, y, w - 48, 22}, v.current.Artist, "muted", 15, false, true)
	y += 24
	if !v.lyricsOpen {
		s.button(rect{(w - 140) / 2, y, 140, 32}, tr("lyrics", v.lang), "lyrics", "lyrics", false)
		y += buttonH
	}
	cx := w / 2
	s.flatButton(rect{cx - 78, y + 4, 36, 40}, "skip_previous", "previous", false)
	s.button(rect{cx - 22, y, 44, 44}, "", playIcon(v.playing, v.loading), "toggle", true)
	s.flatButton(rect{cx + 42, y + 4, 36, 40}, "skip_next", "next", false)
	y += 50
	addTimedSeek(s, v, rect{24, y, w - 48, 20})
}

func playIcon(playing, loading bool) string {
	if loading {
		return "hourglass_empty"
	}
	if playing {
		return "pause"
	}
	return "play_arrow"
}
func titleLineCount(title string, width, size int) int {
	if width <= 0 {
		return 1
	}
	lines, used := 1, 0
	limit := max(1, (width-12)*1000/max(1, size))
	for _, word := range strings.Fields(title) {
		wordWidth := 0
		for _, r := range word {
			wordWidth += lyricRuneWidth(r)
		}
		if used > 0 && used+380+wordWidth > limit {
			lines++
			used = 0
		}
		if used > 0 {
			used += 380
		}
		used += wordWidth
		if used > limit {
			lines += (used - 1) / limit
			used %= limit
		}
	}
	return min(5, lines)
}
func addTimedSeek(s *scene, v view, r rect) {
	s.add(element{kind: "time", box: rect{r.X, r.Y, 38, r.H}, text: "elapsed", color: "muted", size: 12})
	if v.duration > 0 && !math.IsNaN(v.duration) && !math.IsInf(v.duration, 0) {
		s.add(element{kind: "time", box: rect{r.X + r.W - 38, r.Y, 38, r.H}, text: "duration", color: "muted", size: 12, center: true})
	} else {
		s.label(rect{r.X + r.W - 38, r.Y, 38, r.H}, "—", "muted", 12, false, true)
	}
	addSeek(s, v, rect{r.X + 44, r.Y, max(1, r.W-88), r.H})
}
func addSeek(s *scene, v view, r rect) {
	if !v.hasCurrent || v.duration <= 0 || math.IsNaN(v.duration) || math.IsInf(v.duration, 0) {
		s.panel(rect{r.X, r.Y + r.H/2 - 2, r.W, 4}, "surface3", 2)
		return
	}
	s.add(element{kind: "seekbar", box: r})
	s.add(element{kind: "target", box: rect{r.X, r.Y - 5, r.W, r.H + 10}, action: "seek"})
}
func addSlider(s *scene, r rect, f float64, action string) {
	f = max(0, min(1, f))
	s.volume = f
	s.add(element{kind: "slider", box: r, text: action})
	s.add(element{kind: "target", box: rect{r.X, r.Y - 5, r.W, r.H + 10}, action: action})
}
