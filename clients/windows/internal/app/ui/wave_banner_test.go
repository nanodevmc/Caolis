package ui

import "testing"

func TestWaveBannerOnlyOnWavePage(t *testing.T) {
	for _, page := range []string{"home", "wave"} {
		scene := BuildScene(View{Page: page, Lang: "en"}, 1200, 720)
		hasPlayWave, hasSleeve := false, false
		for _, item := range scene.Items {
			hasPlayWave = hasPlayWave || item.Action == "play-wave"
			hasSleeve = hasSleeve || item.Kind == "sleeve"
		}
		want := page == "wave"
		if hasPlayWave != want || hasSleeve != want {
			t.Errorf("%s: wave button %v, sleeve %v, want %v", page, hasPlayWave, hasSleeve, want)
		}
	}
}
