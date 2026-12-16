package online

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCatalogSources(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/commons":
			if r.URL.Query().Get("gsrsearch") != "intitle:piano filetype:audio" {
				t.Errorf("unexpected Commons query %s", r.URL.RawQuery)
			}
			fmt.Fprint(w, `{"query":{"pages":[{"title":"File:Piano.ogg","index":1,"imageinfo":[{"url":"https://example.org/piano.ogg?tracking=1","descriptionurl":"https://commons.wikimedia.org/wiki/File:Piano.ogg","mime":"audio/ogg","extmetadata":{"LicenseShortName":{"value":"CC BY 4.0"},"Artist":{"value":"<b>Player</b>"},"ObjectName":{"value":"Piano"},"Duration":{"value":180}}}]},{"title":"File:Restricted.ogg","index":2,"imageinfo":[{"url":"https://example.org/no.ogg","mime":"audio/ogg","extmetadata":{"LicenseShortName":{"value":"CC BY-NC 4.0"}}}]}]}}`)
		case "/deezer":
			if r.URL.Query().Get("q") != "piano" {
				t.Error("missing Deezer query")
			}
			fmt.Fprint(w, `{"data":[{"id":123,"title":"Piano","link":"https://www.deezer.com/track/123","duration":180,"artist":{"name":"Player"},"album":{"title":"Album","cover_medium":"https://example.org/cover.jpg"}}]}`)
		case "/itunes":
			fmt.Fprint(w, `{"results":[{"trackId":456,"trackName":"Piano","artistName":"Player","trackViewUrl":"https://music.apple.com/track/456","trackTimeMillis":180000}]}`)
		case "/audius/tracks/search":
			if r.URL.Query().Get("app_name") != "Caolis" {
				t.Error("missing Audius app name")
			}
			fmt.Fprint(w, `{"data":[{"id":"abc","title":"Piano","is_streamable":true,"permalink":"/player/piano","user":{"name":"Player"},"artwork":{"480x480":"https://example.org/cover.jpg","mirrors":[]}},{"id":"locked","is_streamable":true,"is_stream_gated":true},{"id":"deleted","is_streamable":true,"is_delete":true}]}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	c := NewCatalog()
	c.client, c.commons, c.deezer, c.itunes = server.Client(), server.URL+"/commons", server.URL+"/deezer", server.URL+"/itunes"
	c.audius = server.URL + "/audius"
	for _, source := range []string{"deezer", "itunes"} {
		tracks, err := c.SearchSource(context.Background(), "piano", source)
		if err != nil || len(tracks) != 0 {
			t.Fatalf("%s exposed catalog previews: %+v, %v", source, tracks, err)
		}
	}
	for _, source := range []string{"audius", "commons"} {
		tracks, err := c.SearchSource(context.Background(), "piano", source)
		if err != nil || len(tracks) != 1 {
			t.Fatalf("%s: tracks=%+v err=%v", source, tracks, err)
		}
		if tracks[0].Artist != "Player" || tracks[0].PageURL == "" {
			t.Errorf("%s: missing attribution: %+v", source, tracks[0])
		}
		if source == "commons" && tracks[0].StreamURL != "https://example.org/piano.ogg" {
			t.Errorf("unexpected Commons stream %s", tracks[0].StreamURL)
		}
		if source == "audius" && tracks[0].StreamURL != server.URL+"/audius/tracks/abc/stream?app_name=Caolis" {
			t.Errorf("unexpected Audius stream %s", tracks[0].StreamURL)
		}
	}
}

func TestArtistSummaryRequiresMatchingMusician(t *testing.T) {
	if !musicSummary(wikiSummary{Title: "Daft Punk", Description: "French electronic music duo", Extract: "A French band"}, "Daft Punk") {
		t.Fatal("expected music summary")
	}
	if musicSummary(wikiSummary{Title: "Prince", Description: "royal title", Extract: "A royal title"}, "Prince") {
		t.Fatal("unrelated article should be rejected")
	}
	if openLicense("CC BY-NC-SA 4.0") || openLicense("CC BY-ND 4.0") || !openLicense("CC0") {
		t.Fatal("unexpected license classification")
	}
}
