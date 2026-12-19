package core

import (
	"encoding/binary"
	"encoding/json"
	"math"
	"strings"
	"testing"
)

func TestTrackSearchTitle(t *testing.T) {
	if got := TrackSearchTitle("Ты чё обиделась (hitmo.net)"); got != "Ты чё обиделась" {
		t.Fatalf("unexpected title %q", got)
	}
}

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

func TestRankTrackIDsJSONReturnsOnlyOrderedIDs(t *testing.T) {
	input := `{"tracks":[{"id":"plain","title":"A"},{"id":"liked","title":"B","liked":true}],"signals":{}}`
	var ids []string
	if err := json.Unmarshal([]byte(RankTrackIDsJSON(input)), &ids); err != nil {
		t.Fatal(err)
	}
	if len(ids) != 2 || ids[0] != "liked" || ids[1] != "plain" {
		t.Fatalf("unexpected IDs: %v", ids)
	}
	if got := RankTrackIDsJSON(`{"tracks":`); !strings.Contains(got, `"error"`) {
		t.Fatalf("invalid input: %s", got)
	}
}

func TestRankTrackIDsWithBinaryFeatures(t *testing.T) {
	input := `{"tracks":[{"id":"other","title":"A"},{"id":"similar","title":"B"}],"signals":{"audioProfile":[` + strings.Repeat("1,", 127) + `1]}}`
	record := make([]byte, 4+128*4)
	binary.LittleEndian.PutUint32(record, 1)
	for i := 0; i < 128; i++ {
		binary.LittleEndian.PutUint32(record[4+i*4:], math.Float32bits(1))
	}
	var ids []string
	if err := json.Unmarshal([]byte(RankTrackIDsWithFeaturesJSON(input, record)), &ids); err != nil {
		t.Fatal(err)
	}
	if len(ids) != 2 || ids[0] != "similar" {
		t.Fatalf("unexpected IDs: %v", ids)
	}
	badIndex := append([]byte(nil), record...)
	binary.LittleEndian.PutUint32(badIndex, 2)
	badValue := append([]byte(nil), record...)
	binary.LittleEndian.PutUint32(badValue[4:], math.Float32bits(float32(math.NaN())))
	for _, data := range [][]byte{record[:3], badIndex, badValue, append(append([]byte(nil), record...), record...)} {
		if got := RankTrackIDsWithFeaturesJSON(input, data); !strings.Contains(got, `"error"`) {
			t.Fatalf("invalid feature data accepted: %s", got)
		}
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

func TestRankTracksJSONCombinesImportedLanguageTags(t *testing.T) {
	input := `{"tracks":[{"id":"en","title":"A","language":"English"},{"id":"ru","title":"B","language":"Russian"}],"signals":{"languagePlayCounts":{"ru":2,"Русский":3,"en":4}}}`
	var got []struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal([]byte(RankTracksJSON(input)), &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].ID != "ru" {
		t.Fatalf("unexpected language ranking: %+v", got)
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
