package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/nanodevmc/caolis/internal/netcache"
	"github.com/nanodevmc/caolis/internal/online"
)

var audioCacheMu sync.Mutex

// Only known provider hosts may be proxied, including after redirects.
func providerHost(host string) bool {
	host = strings.ToLower(host)
	if host == "zaycev.ember.zerocdn.com" {
		return true
	}
	for _, domain := range []string{"archive.org", "upload.wikimedia.org", "dzcdn.net", "mzstatic.com", "zaycev.net", "audius.co", "audius.org"} {
		if host == domain || strings.HasSuffix(host, "."+domain) {
			return true
		}
	}
	return false
}

func safeProviderURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "https" && u.User == nil && (u.Port() == "" || u.Port() == "443") && providerHost(u.Hostname())
}

func (s *AppService) onlineHTTP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var kind string
		for _, prefix := range []string{"/online-art/", "/online-media/"} {
			if strings.HasPrefix(r.URL.Path, prefix) {
				kind = prefix
				break
			}
		}
		if kind == "" {
			next.ServeHTTP(w, r)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		id := strings.TrimPrefix(r.URL.Path, kind)
		track, ok := s.getOnlineTrack(id)
		if !ok || strings.ContainsAny(id, `/\\`) {
			http.NotFound(w, r)
			return
		}
		s.mu.RLock()
		address := s.onlineArtwork[id]
		s.mu.RUnlock()
		if kind == "/online-media/" {
			address = track.StreamURL
			if zaycevID, ok := online.ZaycevStreamID(address); ok {
				resolved, err := s.online.ResolveZaycevStream(r.Context(), zaycevID)
				if err != nil {
					http.Error(w, "Zaycev playback unavailable", http.StatusBadGateway)
					return
				}
				address = resolved
			}
		}
		if !safeProviderURL(address) {
			http.NotFound(w, r)
			return
		}
		open := kind == "/online-media/" && !track.Preview && (track.Source == "Internet Archive" || strings.HasPrefix(track.Source, "Wikimedia Commons"))
		cachePath := ""
		if open && s.artCache != "" {
			sum := sha256.Sum256([]byte(address))
			cachePath = filepath.Join(filepath.Dir(s.artCache), "open-audio", fmt.Sprintf("%x.audio", sum))
			if file, err := os.Open(cachePath); err == nil {
				defer file.Close()
				if info, err := file.Stat(); err == nil {
					_ = os.Chtimes(cachePath, time.Now(), time.Now())
					parsed, _ := url.Parse(address)
					http.ServeContent(w, r, filepath.Base(parsed.Path), info.ModTime(), file)
					return
				}
			}
		}
		client := netcache.NewClient(30 * time.Second)
		if kind == "/online-media/" {
			client = &http.Client{Timeout: 10 * time.Minute}
			if track.Source == "Zaycev.net" {
				transport := http.DefaultTransport.(*http.Transport).Clone()
				transport.TLSHandshakeTimeout = 5 * time.Second
				transport.ResponseHeaderTimeout = 12 * time.Second
				defer transport.CloseIdleConnections()
				client.Transport = transport
			}
		}
		client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
			if len(via) >= 8 || !safeProviderURL(req.URL.String()) {
				return fmt.Errorf("unsupported redirect")
			}
			return nil
		}
		req, err := http.NewRequestWithContext(r.Context(), r.Method, address, nil)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		if value := r.Header.Get("Range"); value != "" {
			req.Header.Set("Range", value)
		}
		if track.Source == "Zaycev.net" {
			req.Header.Set("Referer", "https://zaycev.net/")
			req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; Caolis/0.1)")
		}
		var resp *http.Response
		attempts := 1
		if track.Source == "Zaycev.net" && kind == "/online-media/" {
			attempts = 3
		}
		for i := 0; i < attempts; i++ {
			resp, err = client.Do(req.Clone(r.Context()))
			if err == nil || r.Context().Err() != nil {
				break
			}
		}
		if err != nil {
			http.Error(w, "upstream unavailable", http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()
		for _, key := range []string{"Content-Type", "Content-Length", "Content-Range", "Accept-Ranges", "Cache-Control"} {
			if value := resp.Header.Get(key); value != "" {
				w.Header().Set(key, value)
			}
		}
		w.WriteHeader(resp.StatusCode)
		if r.Method == http.MethodHead {
			return
		}
		var temp *os.File
		complete := resp.StatusCode == http.StatusOK && resp.ContentLength > 0 && resp.ContentLength <= 128<<20
		if resp.StatusCode == http.StatusPartialContent && resp.ContentLength > 0 && resp.ContentLength <= 128<<20 {
			var start, end, size int64
			if _, err := fmt.Sscanf(resp.Header.Get("Content-Range"), "bytes %d-%d/%d", &start, &end, &size); err == nil {
				complete = start == 0 && end == size-1 && size == resp.ContentLength
			}
		}
		policy := strings.ToLower(resp.Header.Get("Cache-Control"))
		if cachePath != "" && complete && !strings.Contains(policy, "no-store") && !strings.Contains(policy, "no-cache") && !strings.Contains(policy, "private") {
			if os.MkdirAll(filepath.Dir(cachePath), 0700) == nil {
				temp, _ = os.CreateTemp(filepath.Dir(cachePath), ".partial-")
			}
		}
		if temp == nil {
			_, _ = io.Copy(w, resp.Body)
			return
		}
		defer os.Remove(temp.Name())
		n, copyErr := io.Copy(io.MultiWriter(w, temp), resp.Body)
		closeErr := temp.Close()
		if copyErr == nil && closeErr == nil && n == resp.ContentLength {
			audioCacheMu.Lock()
			_ = os.Remove(cachePath)
			_ = os.Rename(temp.Name(), cachePath)
			trimAudioCache(filepath.Dir(cachePath))
			audioCacheMu.Unlock()
		}
	})
}

func trimAudioCache(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	type item struct {
		path     string
		size     int64
		modified time.Time
	}
	var files []item
	var total int64
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".audio") {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		total += info.Size()
		files = append(files, item{filepath.Join(dir, entry.Name()), info.Size(), info.ModTime()})
	}
	if total <= 1024<<20 {
		return
	}
	sort.Slice(files, func(i, j int) bool { return files[i].modified.Before(files[j].modified) })
	for _, file := range files {
		if total <= 1024<<20 {
			break
		}
		if os.Remove(file.path) == nil {
			total -= file.size
		}
	}
}
