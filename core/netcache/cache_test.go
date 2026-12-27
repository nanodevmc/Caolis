package netcache

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestPruneExpiredOnlyRemovesOwnedEntries(t *testing.T) {
	dir := t.TempDir()
	now := time.Now()
	names := []string{strings.Repeat("a", 64) + ".cache", strings.Repeat("b", 64) + ".cache", "other.cache", strings.Repeat("c", 64) + ".cache"}
	for i, name := range names {
		content := "invalid\n"
		if i < 2 {
			expires := now.Add(time.Duration(i*2-1) * time.Hour).Unix()
			content = fmt.Sprintf("{\"expires\":%d,\"header\":{}}\nbody", expires)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	(&diskCache{dir: dir}).pruneExpired(now)
	for i, name := range names {
		_, err := os.Stat(filepath.Join(dir, name))
		if i == 0 && !os.IsNotExist(err) || i != 0 && err != nil {
			t.Errorf("entry %d: unexpected stat error %v", i, err)
		}
	}
}

func TestPersistentCacheAndPrivateRequests(t *testing.T) {
	dir := t.TempDir()
	if err := Configure(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = Configure("") })
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.URL.Path == "/private" {
			w.Header().Set("Cache-Control", "no-store")
		}
		_, _ = io.WriteString(w, "response")
	}))
	defer server.Close()
	client := NewClient(time.Second)
	get := func(path, auth string) {
		req, _ := http.NewRequest(http.MethodGet, server.URL+path, nil)
		if auth != "" {
			req.Header.Set("Authorization", auth)
		}
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		if err != nil || string(body) != "response" {
			t.Fatalf("body=%q err=%v", body, err)
		}
	}
	get("/public", "")
	if err := Configure(dir); err != nil {
		t.Fatal(err)
	} // survives a new cache instance
	get("/public", "")
	get("/private", "")
	get("/private", "")
	get("/public", "Bearer secret")
	get("/public", "Bearer secret")
	if calls.Load() != 5 {
		t.Fatalf("got %d network calls, want 5", calls.Load())
	}
}

func TestCacheSeparatesAcceptedEncodings(t *testing.T) {
	if err := Configure(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = Configure("") })
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.Header().Set("Vary", "Accept-Encoding")
		_, _ = io.WriteString(w, r.Header.Get("Accept-Encoding"))
	}))
	defer server.Close()
	client := NewClient(time.Second)
	for _, encoding := range []string{"identity", "br", "identity", "br"} {
		req, _ := http.NewRequest(http.MethodGet, server.URL, nil)
		req.Header.Set("Accept-Encoding", encoding)
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if err != nil || string(body) != encoding {
			t.Fatalf("encoding %q: %q, %v", encoding, body, err)
		}
	}
	if calls.Load() != 2 {
		t.Fatalf("got %d requests, want 2", calls.Load())
	}
}
