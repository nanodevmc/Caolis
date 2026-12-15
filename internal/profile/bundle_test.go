package profile

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestMarshalBoundsAndNormalizesPreferenceBundle(t *testing.T) {
	encoded, err := (Bundle{
		ProfileName:      "  Nova  ",
		PreferredArtists: []string{" Artist ", "artist", ""},
		ArtistPlays:      map[string]int{"Artist": 3, "": 7, "Noise": -2},
	}).Marshal()
	if err != nil {
		t.Fatal(err)
	}
	var got Bundle
	if err := json.Unmarshal([]byte(encoded), &got); err != nil {
		t.Fatal(err)
	}
	if got.Schema != Schema || got.ProfileName != "Nova" || len(got.PreferredArtists) != 1 || got.ArtistPlays["artist"] != 3 {
		t.Fatalf("unexpected normalized profile: %+v", got)
	}
	if strings.Contains(encoded, "Noise") {
		t.Fatalf("negative play counts must be dropped: %s", encoded)
	}
}

func TestMarshalRejectsMalformedAudioFeatureProfile(t *testing.T) {
	_, err := (Bundle{AudioFeatures: make([]float32, 127)}).Marshal()
	if err == nil {
		t.Fatal("expected invalid feature vector to be rejected")
	}
}
