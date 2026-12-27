package releaseinfo

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	caolis "github.com/nanodevmc/caolis"
)

func TestVersionAndChangelog(t *testing.T) {
	if err := Validate(); err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{"", "v1.2.3", "01.2.3", "1.2", "1.1000.0", "2100.0.0", "1.2.3-beta"} {
		if _, err := ParseVersion(value); err == nil {
			t.Errorf("accepted %q", value)
		}
	}
	a, _ := ParseVersion("1.10.0")
	b, _ := ParseVersion("1.9.99")
	if !a.NewerThan(b) || b.NewerThan(a) || a.NewerThan(a) {
		t.Fatal("incorrect version ordering")
	}
	history := "1.2.0 (18.12.2026)\r\nRu:\r\n- Один\r\nEn:\r\n- One\r\n1.1.0 (17.12.2026)\r\nRu:\r\n- Старое"
	if got := Notes(history, "1.2.0", "ru"); got != "- Один" {
		t.Fatalf("Russian notes: %q", got)
	}
	if got := Notes(history, "1.2.0", "en"); got != "- One" {
		t.Fatalf("English notes: %q", got)
	}
	section, ok := Section(caolis.Changelog, caolis.Version())
	if !ok || !strings.Contains(section, "Ru:") || !strings.Contains(section, "En:") {
		t.Fatal("current section missing")
	}
}

func TestCheckReleases(t *testing.T) {
	for _, tc := range []struct {
		body           string
		status         int
		newer, failure bool
	}{
		{`{"tag_name":"v0.2.0","body":"Changes"}`, 200, true, false},
		{`{"tag_name":"v0.1.0"}`, 200, false, false},
		{`{"tag_name":"v0.2.0","prerelease":true}`, 200, false, false},
		{`{"tag_name":"v0.2.0","draft":true}`, 200, false, false},
		{`{"tag_name":"v0.2.0/evil"}`, 200, false, true},
		{"", 404, false, false}, {"", 503, false, true}, {"invalid", 200, false, true},
	} {
		t.Run(fmt.Sprintf("%d_%s", tc.status, tc.body), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = fmt.Fprint(w, tc.body)
			}))
			defer server.Close()
			release, err := check(context.Background(), server.Client(), server.URL, "0.1.0")
			if (err != nil) != tc.failure || (release != nil) != tc.newer {
				t.Fatalf("release=%+v err=%v", release, err)
			}
			if release != nil && (release.URL != ReleasePage+"/tag/v0.2.0" || release.Notes != "Changes") {
				t.Fatalf("unexpected release %+v", release)
			}
		})
	}
}

func TestCheckIncludesOnlyVerifiedPlatformAssets(t *testing.T) {
	hash := strings.Repeat("a", 64)
	body := fmt.Sprintf(`{"tag_name":"v0.2.0","assets":[
		{"name":"Caolis-Setup.exe","browser_download_url":"%s/download/v0.2.0/Caolis-Setup.exe","size":10,"state":"uploaded","digest":"sha256:%s"},
		{"name":"Caolis-Android.apk","browser_download_url":"https://evil.example/app.apk","size":10,"state":"uploaded","digest":"sha256:%s"}
	]}`, ReleasePage, hash, hash)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = fmt.Fprint(w, body) }))
	defer server.Close()
	release, err := check(context.Background(), server.Client(), server.URL, "0.1.0")
	if err != nil || release == nil || release.WindowsInstaller == nil || release.AndroidAPK != nil {
		t.Fatalf("release=%+v err=%v", release, err)
	}
}
