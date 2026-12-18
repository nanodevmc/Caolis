package main

import (
	"fmt"
	"sort"
	"time"

	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/internal/listening"
	"github.com/nanodevmc/caolis/internal/recommend"
)

type searchDiagnostic struct {
	Count        int
	Elapsed      time.Duration
	Done, Failed bool
}

type audioDiagnostics struct {
	Underruns                      uint64
	Buffered, MaxRead, MaxCallback time.Duration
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

func (m *model) explainTrack(track domain.Track) {
	cfg := m.settings.SnapshotPreferences()
	s := m.profileSignals(cfg)
	artists, genres := m.profilePreferences(cfg)
	track.Liked = contains(cfg.LikedTrackIDs, track.ID)
	track.AudioFeatures = m.settings.TrackFeatures(track.ID)
	reasons := recommend.Explain(track, recommend.Signals{
		PreferredArtists: artists, PreferredGenres: genres, ArtistPlayCounts: s.ArtistPlays,
		GenrePlayCounts: s.GenrePlays, LanguagePlayCounts: s.LanguagePlays, AudioProfile: cfg.AudioProfile,
	})
	lang := cfg.Language
	m.explanation = []string{track.Title + " · " + track.Artist}
	for _, r := range reasons {
		var line string
		switch r.Kind {
		case "liked":
			line = tr("reasonLiked", lang)
		case "artistPreferred":
			line = fmt.Sprintf(tr("reasonArtistPreferred", lang), r.Value)
		case "artistPlays":
			line = fmt.Sprintf(tr("reasonArtistPlays", lang), r.Value, r.Count)
		case "genrePreferred":
			line = fmt.Sprintf(tr("reasonGenrePreferred", lang), r.Value)
		case "genrePlays":
			line = fmt.Sprintf(tr("reasonGenrePlays", lang), r.Value, r.Count)
		case "languagePlays":
			line = fmt.Sprintf(tr("reasonLanguage", lang), domain.LanguageName(r.Value, lang), r.Count)
		case "sound":
			line = tr("reasonSound", lang)
		default:
			line = tr("reasonDiscovery", lang)
		}
		m.explanation = append(m.explanation, line)
	}
	m.goPage("why")
}

func topCount(counts map[string]int, lang string, languages bool) string {
	keys := make([]string, 0, len(counts))
	for k, n := range counts {
		if n > 0 {
			keys = append(keys, k)
		}
	}
	sort.Slice(keys, func(i, j int) bool {
		if counts[keys[i]] == counts[keys[j]] {
			return keys[i] < keys[j]
		}
		return counts[keys[i]] > counts[keys[j]]
	})
	var result string
	for _, k := range keys[:min(3, len(keys))] {
		name := k
		if languages {
			name = domain.LanguageName(k, lang)
		}
		if result != "" {
			result += " · "
		}
		result += fmt.Sprintf("%s (%d)", name, counts[k])
	}
	return result
}

func statisticsLines(months []listening.MonthSummary, lang string) []string {
	if len(months) == 0 {
		return []string{tr("noStats", lang)}
	}
	var lines []string
	for _, month := range months {
		lines = append(lines, fmt.Sprintf("%s · %s: %d · %s: %d", month.Month, tr("plays", lang), month.Plays, tr("uniqueTracks", lang), month.Tracks))
		if top := topCount(month.Artists, lang, false); top != "" {
			lines = append(lines, tr("artists", lang)+" · "+top)
		}
		if top := topCount(month.Languages, lang, true); top != "" {
			lines = append(lines, tr("languages", lang)+" · "+top)
		}
	}
	return lines
}

func diagnosticLines(audio audioDiagnostics, search map[string]searchDiagnostic, lang string) []string {
	lines := []string{tr("diagnosticAudio", lang),
		fmt.Sprintf("%s · %d", tr("underruns", lang), audio.Underruns),
		fmt.Sprintf("%s · %d ms", tr("buffered", lang), audio.Buffered.Milliseconds()),
		fmt.Sprintf("%s · %d ms", tr("readTime", lang), audio.MaxRead.Milliseconds()),
		fmt.Sprintf("%s · %.2f ms", tr("callbackTime", lang), float64(audio.MaxCallback)/float64(time.Millisecond)),
		tr("diagnosticSearch", lang)}
	for _, name := range []string{"zaycev", "audius", "archive", "commons"} {
		if d, ok := search[name]; ok {
			status := fmt.Sprintf("%d · %d ms", d.Count, d.Elapsed.Milliseconds())
			if !d.Done {
				status = tr("pending", lang)
			} else if d.Failed {
				status = tr("failed", lang)
			}
			lines = append(lines, name+" · "+status)
		}
	}
	return lines
}
