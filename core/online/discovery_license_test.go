package online

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDiscoveryLicenseAllowlist(t *testing.T) {
	tests := []struct {
		license string
		want    bool
	}{
		{"CC BY 4.0", true}, {"cc-by", true}, {"CC0", true},
		{"https://creativecommons.org/licenses/by-sa/4.0/", true},
		{"https://creativecommons.org/publicdomain/zero/1.0/", true},
		{"CC BY-NC 4.0", false}, {"CC BY-ND 4.0", false},
		{"https://creativecommons.org/licenses/by-nc/4.0/", false},
		{"https://creativecommons.org.evil.example/licenses/by/4.0/", false},
		{"All rights reserved", false}, {"", false},
	}
	for _, tt := range tests {
		t.Run(tt.license, func(t *testing.T) {
			if got := openLicense(tt.license); got != tt.want {
				t.Fatalf("openLicense(%q) = %v", tt.license, got)
			}
		})
	}
}

func TestDiscoveryChartFiltersUnlicensedAndPreviews(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/tracks/trending" {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": []any{
			map[string]any{"id": "open", "title": "Open", "duration": 120, "is_streamable": true, "license": "CC BY 4.0", "user": map[string]string{"name": "New"}},
			map[string]any{"id": "closed", "title": "Closed", "duration": 120, "is_streamable": true, "license": "All rights reserved"},
			map[string]any{"id": "short", "title": "Short", "duration": 12, "is_streamable": true, "license": "CC0"},
			map[string]any{"id": "gated", "title": "Gated", "duration": 120, "is_streamable": true, "is_stream_gated": true, "license": "CC0"},
		}})
	}))
	defer server.Close()
	c := NewCatalog()
	c.client, c.audius, c.archive = server.Client(), server.URL, nil
	tracks, err := c.audiusEndpointTracks(context.Background(), server.URL+"/tracks/trending", true)
	if err != nil {
		t.Fatal(err)
	}
	tracks = fullTracks(tracks)
	if len(tracks) != 1 || tracks[0].ID != "audius-open" {
		t.Fatalf("unexpected chart: %+v", tracks)
	}
}

func TestDiscoveryWithoutSeedsDoesNotRequestRandomCharts(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected request without seeds: %s", r.URL.Path)
		http.NotFound(w, r)
	}))
	defer server.Close()
	c := NewCatalog()
	c.client, c.audius = server.Client(), server.URL
	if got := c.DiscoverArtists(context.Background(), nil); len(got) != 0 {
		t.Fatalf("unexpected tracks without seeds: %+v", got)
	}
}

func TestDiscoveryCancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if got := NewCatalog().DiscoverArtists(ctx, []string{"Artist"}); len(got) != 0 {
		t.Fatalf("cancelled discovery returned %+v", got)
	}
}
