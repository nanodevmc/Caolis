package core

import (
	"encoding/binary"
	"encoding/json"
	"math"
	"strings"
	"testing"
)

func TestRankTracksJSONUsesSharedRecommendationEngine(t *testing.T) {
	input := `{"tracks":[{"id":"plain","title":"A"},{"id":"liked","title":"B","liked":true}],"signals":{}}`
	var got []struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal([]byte(RankTracksJSON(input)), &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].ID != "liked" {
		t.Fatalf("shared ranker returned unexpected order: %+v", got)
	}
}

func TestRankTracksJSONAppliesExplicitFeedback(t *testing.T) {
	input := `{"tracks":[{"id":"a","title":"A","artist":"Nova"},{"id":"b","title":"B","artist":"Other"}],"dislikedTracks":[{"id":"a","artist":"Nova"}],"signals":{}}`
	var got []struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal([]byte(RankTracksJSON(input)), &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].ID != "b" {
		t.Fatalf("unexpected ranking: %+v", got)
	}
}

func TestAnalyzePCMReturnsShared128FeatureVector(t *testing.T) {
	const rate = 48_000
	pcm := make([]byte, rate/4*4)
	for i := 0; i < rate/4; i++ {
		value := float32(math.Sin(2 * math.Pi * 440 * float64(i) / rate))
		binary.LittleEndian.PutUint32(pcm[i*4:], math.Float32bits(value))
	}
	features := AnalyzePCM(pcm, rate)
	if len(features) != 128*4 {
		t.Fatalf("got %d feature bytes, want %d", len(features), 128*4)
	}
}

func TestBuildArchiveQueryUsesSharedProviderQuery(t *testing.T) {
	query := BuildArchiveQuery("Jazz trio")
	if query == "" || !containsAll(query, `mediatype:audio`, `format:MP3`, `licenseurl:*creativecommons.org*`, `title:"Jazz"`) {
		t.Fatalf("unexpected shared query: %q", query)
	}
}

func containsAll(value string, required ...string) bool {
	for _, item := range required {
		if !strings.Contains(value, item) {
			return false
		}
	}
	return true
}
