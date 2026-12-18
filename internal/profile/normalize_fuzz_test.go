package profile

import (
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/nanodevmc/caolis/internal/audiofeatures"
)

func FuzzNormalizeProfile(f *testing.F) {
	for _, seed := range []string{
		"{}",
		"{\"profileName\":\"  Музыка 🎵  \",\"preferredArtists\":[\" A \",\"a\",\"\"],\"artistPlays\":{\" A \":3,\"a\":4}}",
		"{\"schema\":\"unsupported\"}",
		"{\"audioFeatures\":[" + strings.Repeat("0,", audiofeatures.FeatureCount-1) + "1]}",
		"null", "", strings.Repeat(" ", 1024),
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input string) {
		normalized, err := NormalizeJSON(input)
		if err != nil {
			return
		}
		var result Bundle
		if err := json.Unmarshal([]byte(normalized), &result); err != nil {
			t.Fatalf("normalized output is invalid JSON: %v", err)
		}
		if utf8.RuneCountInString(result.ProfileName) > MaxNameRunes {
			t.Fatal("profile name exceeds limit")
		}
		if len(result.AudioFeatures) != 0 && !audiofeatures.Valid(result.AudioFeatures) {
			t.Fatal("normalized output contains invalid audio features")
		}
		again, err := NormalizeJSON(normalized)
		if err != nil || again != normalized {
			t.Fatalf("normalization is not idempotent: %v", err)
		}
	})
}
