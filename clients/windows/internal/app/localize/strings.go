package localize

var words = map[string][2]string{
	"home": {"Home", "Главная"}, "search": {"Search", "Поиск"}, "wave": {"My Wave", "Моя волна"}, "liked": {"Liked", "Избранное"}, "library": {"Library", "Медиатека"}, "settings": {"Settings", "Настройки"}, "folder": {"Add folder", "Добавить папку"}, "collection": {"Your collection", "Твоя коллекция"}, "personal": {"Personal audio", "Личная музыка"},
	"homeTitle": {"Your music", "Твоя музыка"}, "homeSub": {"Your library and listening recommendations", "Медиатека и рекомендации по прослушиваниям"}, "waveTitle": {"A mix based on your listening", "Микс по твоим прослушиваниям"}, "playWave": {"Play My Wave", "Запустить мою волну"}, "now": {"Now playing", "Сейчас играет"}, "forYou": {"For you", "Для тебя"}, "forYouSub": {"Based on your listening", "Подборка учитывает твои прослушивания"},
	"searchTitle": {"Track search", "Поиск треков"}, "searchSub": {"Your library and online sources", "Медиатека и онлайн-источники"}, "searchHint": {"Search your library and online", "Поиск треков в медиатеке и онлайн"}, "empty": {"No tracks yet", "Треков пока нет"}, "searching": {"Searching…", "Поиск…"}, "loading": {"Loading…", "Загрузка…"}, "scan": {"Scanning library…", "Сканирование медиатеки…"},
	"queue": {"Queue", "Очередь"}, "lyrics": {"Lyrics", "Текст песни"}, "noLyrics": {"Lyrics were not found", "Текст песни не найден"}, "profile": {"Profile", "Профиль"}, "back": {"Back", "Назад"}, "theme": {"Theme", "Тема"}, "language": {"Language", "Язык"}, "tray": {"Hide to tray on close", "Скрывать в трей при закрытии"}, "recommend": {"Keep recommendations in tray", "Рекомендации в трее"}, "autoplay": {"Autoplay", "Автовоспроизведение"}, "volume": {"Volume", "Громкость"}, "mini": {"Mini player", "Мини-плеер"}, "name": {"Profile name", "Имя профиля"}, "save": {"Save", "Сохранить"}, "export": {"Create transfer QR", "Создать QR для переноса"}, "import": {"Import profile", "Импорт профиля"}, "code": {"Transfer code", "Код переноса"}, "payload": {"QR payload", "Данные QR"}, "noProfile": {"No profile yet", "Профиль ещё не создан"}, "artist": {"Artist", "Исполнитель"}, "openWiki": {"Open artist page", "Открыть страницу исполнителя"}, "next": {"Next", "Далее"}, "skip": {"Skip", "Пропустить"}, "intro1": {"Music on your terms", "Музыка на твоих условиях"}, "intro2": {"Discover your sound", "Открой свой звук"}, "intro3": {"Controls close at hand", "Управление под рукой"}, "introSub1": {"Add a music folder to start your library.", "Добавь папку с музыкой, чтобы начать."}, "introSub2": {"Your listening shapes My Wave.", "Твои прослушивания формируют Мою волну."}, "introSub3": {"Use the player, queue and tray from anywhere.", "Управляй плеером, очередью и треем."}, "finish": {"Finish", "Готово"}, "close": {"Close", "Закрыть"},
}

func init() {
	for k, v := range map[string][2]string{
		"interfaceSection":      {"Interface", "Интерфейс"},
		"playbackSection":       {"Playback", "Воспроизведение"},
		"recommendationSection": {"Recommendations", "Рекомендации"},
		"maintenanceSection":    {"Updates and history", "Обновления и история"},
		"qrTooLarge":            {"This profile is too large for a QR code.", "Профиль слишком большой для QR-кода."},
		"qrRenderFailed":        {"Could not display the QR code", "Не удалось показать QR-код"},
		"localProfile":          {"Local profile", "Локальный профиль"},
		"profileAbout":          {"Your preferences and listening history stay on this device. Transfer them with an encrypted QR code.", "Предпочтения и история остаются на устройстве. Для переноса используй зашифрованный QR-код."},
		"createProfile":         {"Create profile", "Создать профиль"}, "editProfile": {"Edit profile", "Изменить профиль"},
		"transferProfile":  {"Profile transfer", "Перенос профиля"},
		"transferAbout":    {"Import a profile from another device using its QR image or copied data and transfer code.", "Импортируй профиль с другого устройства по QR-изображению или скопированным данным и коду переноса."},
		"profileListening": {"Listening overview", "Обзор прослушиваний"},
		"profilePlays":     {"Plays on this device", "Прослушиваний на устройстве"}, "profileTracks": {"Tracks played", "Прослушано треков"},
		"topArtists": {"Top artists", "Частые исполнители"}, "topGenres": {"Top genres", "Частые жанры"},
		"waveOnline":   {"Artist names are used to find tracks on Zaycev.net.", "Для поиска треков имена исполнителей передаются в Zaycev.net."},
		"noArtistInfo": {"Artist information was not found", "Информация об исполнителе не найдена"},
		"on":           {"On", "Вкл."}, "off": {"Off", "Выкл."}, "en": {"English", "English"}, "ru": {"Русский", "Русский"},
		"animations": {"Animations", "Анимации"}, "systemMotion": {"System", "Система"},
		"dark-ink": {"Ink", "Чернила"}, "dark-lime": {"Lime", "Лайм"}, "dark-ocean": {"Ocean", "Океан"}, "dark-violet": {"Violet", "Фиолетовый"}, "dark-amber": {"Amber", "Янтарь"},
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

func Translate(key, lang string) string {
	p, ok := words[key]
	if !ok {
		return key
	}
	if lang == "ru" {
		return p[1]
	}
	return p[0]
}

func init() {
	for key, value := range map[string][2]string{
		"diagnostics":      {"Diagnostics", "Диагностика"},
		"statistics":       {"Listening statistics", "Статистика прослушиваний"},
		"why":              {"Why this track?", "Почему этот трек?"},
		"refresh":          {"Refresh", "Обновить"},
		"diagnosticAudio":  {"Audio output", "Аудиовыход"},
		"diagnosticSearch": {"Search providers", "Источники поиска"},
		"underruns":        {"Buffer underruns", "Опустошения буфера"},
		"buffered":         {"Buffered", "В буфере"},
		"readTime":         {"Longest decode/read", "Макс. декодирование/чтение"},
		"callbackTime":     {"Longest audio callback", "Макс. время аудиовызова"},
		"pending":          {"Searching", "Поиск"}, "failed": {"Unavailable", "Недоступен"},
		"plays": {"Plays", "Прослушивания"}, "uniqueTracks": {"Tracks", "Треки"},
		"artists": {"Artists", "Исполнители"}, "languages": {"Languages", "Языки"},
		"reasonLiked":           {"You liked this track", "Тебе нравится этот трек"},
		"reasonArtistPreferred": {"You like %s", "Тебе нравится %s"},
		"reasonArtistPlays":     {"%s · %d plays", "%s · прослушиваний: %d"},
		"reasonGenrePreferred":  {"You like the genre %s", "Тебе нравится жанр %s"},
		"reasonGenrePlays":      {"Genre %s · %d plays", "Жанр %s · прослушиваний: %d"},
		"reasonLanguage":        {"%s · %d plays", "%s · прослушиваний: %d"},
		"reasonSound":           {"Its sound is close to your listening profile", "Звучание похоже на твой музыкальный профиль"},
		"reasonDiscovery":       {"A discovery from your library", "Находка из твоей медиатеки"},
	} {
		words[key] = value
	}
}

// Entries returns a copy for translation validation.
func Entries() map[string][2]string {
	out := make(map[string][2]string, len(words))
	for k, v := range words {
		out[k] = v
	}
	return out
}
