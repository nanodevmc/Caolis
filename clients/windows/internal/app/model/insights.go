package model

import (
	"fmt"
	"sort"
	"time"

	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/internal/listening"
	"github.com/nanodevmc/caolis/internal/recommend"
	"github.com/nanodevmc/caolis/windows/internal/app/localize"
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

func (m *Model) ExplainTrack(track domain.Track) {
	cfg := m.Settings.SnapshotPreferences()
	s := m.ProfileSignals(cfg)
	artists, genres := m.profilePreferences(cfg)
	track.Liked = Contains(cfg.LikedTrackIDs, track.ID)
	track.AudioFeatures = m.Settings.TrackFeatures(track.ID)
	reasons := recommend.Explain(track, recommend.Signals{
		ArtistRatings:    cfg.ArtistRatings,
		PreferredArtists: artists, PreferredGenres: genres, ArtistPlayCounts: s.ArtistPlays,
		GenrePlayCounts: s.GenrePlays, LanguagePlayCounts: s.LanguagePlays, AudioProfile: cfg.AudioProfile,
	})
	lang := cfg.Language
	m.Explanation = []string{track.Title + " · " + track.Artist}
	for _, r := range reasons {
		var line string
		switch r.Kind {
		case "liked":
			line = localize.Translate("reasonLiked", lang)
		case "artistPreferred":
			line = fmt.Sprintf(localize.Translate("reasonArtistPreferred", lang), r.Value)
		case "artistPlays":
			line = fmt.Sprintf(localize.Translate("reasonArtistPlays", lang), r.Value, r.Count)
		case "genrePreferred":
			line = fmt.Sprintf(localize.Translate("reasonGenrePreferred", lang), r.Value)
		case "genrePlays":
			line = fmt.Sprintf(localize.Translate("reasonGenrePlays", lang), r.Value, r.Count)
		case "languagePlays":
			line = fmt.Sprintf(localize.Translate("reasonLanguage", lang), domain.LanguageName(r.Value, lang), r.Count)
		case "sound":
			line = localize.Translate("reasonSound", lang)
		default:
			line = localize.Translate("reasonDiscovery", lang)
		}
		m.Explanation = append(m.Explanation, line)
	}
	m.GoPage("why")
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

func StatisticsLines(months []listening.MonthSummary, lang string) []string {
	if len(months) == 0 {
		return []string{localize.Translate("noStats", lang)}
	}
	var lines []string
	for _, month := range months {
		lines = append(lines, fmt.Sprintf("%s · %s: %d · %s: %d", month.Month, localize.Translate("plays", lang), month.Plays, localize.Translate("uniqueTracks", lang), month.Tracks))
		if top := topCount(month.Artists, lang, false); top != "" {
			lines = append(lines, localize.Translate("artists", lang)+" · "+top)
		}
		if top := topCount(month.Languages, lang, true); top != "" {
			lines = append(lines, localize.Translate("languages", lang)+" · "+top)
		}
	}
	return lines
}

func diagnosticLines(audio audioDiagnostics, search map[string]searchDiagnostic, lang string) []string {
	lines := []string{localize.Translate("diagnosticAudio", lang),
		fmt.Sprintf("%s · %d", localize.Translate("underruns", lang), audio.Underruns),
		fmt.Sprintf("%s · %d ms", localize.Translate("buffered", lang), audio.Buffered.Milliseconds()),
		fmt.Sprintf("%s · %d ms", localize.Translate("readTime", lang), audio.MaxRead.Milliseconds()),
		fmt.Sprintf("%s · %.2f ms", localize.Translate("callbackTime", lang), float64(audio.MaxCallback)/float64(time.Millisecond)),
		localize.Translate("diagnosticSearch", lang)}
	for _, name := range []string{"zaycev", "audius", "archive", "commons"} {
		if d, ok := search[name]; ok {
			status := fmt.Sprintf("%d · %d ms", d.Count, d.Elapsed.Milliseconds())
			if !d.Done {
				status = localize.Translate("pending", lang)
			} else if d.Failed {
				status = localize.Translate("failed", lang)
			}
			lines = append(lines, name+" · "+status)
		}
	}
	return lines
}
