package profile

import (
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/nanodevmc/caolis/internal/audiofeatures"
	"github.com/nanodevmc/caolis/internal/recommend"
)

const Schema = "caolis-profile/v1"
const MaxNameRunes = 48

// LimitName keeps names entered in either client within the transfer limit.
func LimitName(value string) string {
	value = strings.TrimSpace(value)
	if utf8.RuneCountInString(value) > MaxNameRunes {
		value = string([]rune(value)[:MaxNameRunes])
	}
	return strings.TrimSpace(value)
}

type Bundle struct {
	ArtistRatings    map[string]int `json:"artistRatings,omitempty"`
	Schema           string         `json:"schema"`
	ProfileName      string         `json:"profileName,omitempty"`
	PreferredArtists []string       `json:"preferredArtists,omitempty"`
	PreferredGenres  []string       `json:"preferredGenres,omitempty"`
	ArtistPlays      map[string]int `json:"artistPlays,omitempty"`
	GenrePlays       map[string]int `json:"genrePlays,omitempty"`
	LanguagePlays    map[string]int `json:"languagePlays,omitempty"`
	AudioFeatures    []float32      `json:"audioFeatures,omitempty"`
	CreatedAt        time.Time      `json:"createdAt"`
}

func (bundle Bundle) Marshal() (string, error) {
	bundle.Schema = Schema
	bundle.ProfileName = strings.TrimSpace(bundle.ProfileName)
	if utf8.RuneCountInString(bundle.ProfileName) > MaxNameRunes {
		return "", errors.New("profile name is too long")
	}
	bundle.ArtistRatings = recommend.CleanArtistRatings(bundle.ArtistRatings)
	bundle.PreferredArtists = cleanList(bundle.PreferredArtists)
	bundle.PreferredGenres = cleanList(bundle.PreferredGenres)
	bundle.ArtistPlays = cleanCounts(bundle.ArtistPlays)
	bundle.GenrePlays = cleanCounts(bundle.GenrePlays)
	bundle.LanguagePlays = cleanCounts(bundle.LanguagePlays)
	if len(bundle.AudioFeatures) != 0 && !audiofeatures.Valid(bundle.AudioFeatures) {
		return "", errors.New("audio feature profile must contain 128 finite values between 0 and 1")
	}
	if bundle.CreatedAt.IsZero() {
		bundle.CreatedAt = time.Now().UTC()
	}
	encoded, err := json.Marshal(bundle)
	return string(encoded), err
}

func cleanList(values []string) []string {
	seen := make(map[string]bool)
	cleaned := make([]string, 0, min(len(values), 64))
	for _, value := range values {
		value = strings.TrimSpace(value)
		key := strings.ToLower(value)
		if value == "" || utf8.RuneCountInString(value) > 100 || seen[key] {
			continue
		}
		seen[key] = true
		cleaned = append(cleaned, value)
		if len(cleaned) == 64 {
			break
		}
	}
	sort.Slice(cleaned, func(i, j int) bool { return strings.ToLower(cleaned[i]) < strings.ToLower(cleaned[j]) })
	return cleaned
}

func cleanCounts(values map[string]int) map[string]int {
	normalized := make(map[string]int, len(values))
	for key, count := range values {
		key = strings.ToLower(strings.TrimSpace(key))
		if key != "" && utf8.RuneCountInString(key) <= 100 && count > 0 {
			normalized[key] = min(1_000_000, normalized[key]+min(count, 1_000_000))
		}
	}
	keys := make([]string, 0, len(normalized))
	for key := range normalized {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		if normalized[keys[i]] == normalized[keys[j]] {
			return keys[i] < keys[j]
		}
		return normalized[keys[i]] > normalized[keys[j]]
	})
	if len(keys) > 64 {
		keys = keys[:64]
	}
	cleaned := make(map[string]int, len(keys))
	for _, key := range keys {
		cleaned[key] = normalized[key]
	}
	return cleaned
}
