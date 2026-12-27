// Package netcache provides a bounded, private disk cache for public HTTP GETs.
package netcache

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const maxBody = 4 << 20
const maxDisk = 128 << 20

type diskCache struct {
	dir       string
	mu        sync.Mutex
	lastPrune time.Time
}

var active atomic.Pointer[diskCache]

// Configure enables caching in an app-owned directory. An empty path disables it.
func Configure(dir string) error {
	if dir == "" {
		active.Store(nil)
		return nil
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	active.Store(&diskCache{dir: dir})
	return nil
}

func NewClient(timeout time.Duration) *http.Client {
	return &http.Client{Timeout: timeout, Transport: transport{base: http.DefaultTransport}}
}

type transport struct{ base http.RoundTripper }

type entry struct {
	Expires int64       `json:"expires"`
	Header  http.Header `json:"header"`
}

func (t transport) RoundTrip(req *http.Request) (*http.Response, error) {
	c := active.Load()
	policy := strings.ToLower(req.Header.Get("Cache-Control"))
	if c == nil || req.Method != http.MethodGet || req.Header.Get("Authorization") != "" || req.Header.Get("Cookie") != "" || req.Header.Get("Range") != "" || strings.Contains(policy, "no-cache") || strings.Contains(policy, "no-store") {
		return t.base.RoundTrip(req)
	}
	for key := range req.URL.Query() {
		if strings.Contains(strings.ToLower(key), "token") || strings.Contains(strings.ToLower(key), "key") {
			return t.base.RoundTrip(req)
		}
	}
	sum := sha256.Sum256([]byte(req.URL.String() + "\n" + req.Header.Get("Accept") + "\n" + req.Header.Get("Accept-Language") + "\n" + req.Header.Get("Accept-Encoding")))
	path := filepath.Join(c.dir, hex.EncodeToString(sum[:])+".cache")
	if resp := c.read(path, req); resp != nil {
		return resp, nil
	}
	resp, err := t.base.RoundTrip(req)
	if err != nil {
		return nil, err
	}
	ttl := lifetime(resp)
	if resp.StatusCode != http.StatusOK || ttl <= 0 || resp.Header.Get("Set-Cookie") != "" || resp.ContentLength > maxBody {
		return resp, nil
	}
	// Read at most one byte beyond the limit. Preserve the unread tail for larger responses.
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	if err != nil {
		resp.Body.Close()
		return nil, err
	}
	if len(body) > maxBody {
		resp.Body = &joinedBody{Reader: io.MultiReader(bytes.NewReader(body), resp.Body), Closer: resp.Body}
		return resp, nil
	}
	resp.Body.Close()
	resp.Body = io.NopCloser(bytes.NewReader(body))
	c.write(path, entry{Expires: time.Now().Add(ttl).Unix(), Header: resp.Header.Clone()}, body)
	return resp, nil
}

type joinedBody struct {
	io.Reader
	io.Closer
}

func lifetime(resp *http.Response) time.Duration {
	for _, vary := range strings.Split(strings.ToLower(resp.Header.Get("Vary")), ",") {
		switch strings.TrimSpace(vary) {
		case "", "accept", "accept-language", "accept-encoding":
		default:
			return 0
		}
	}
	ttl := 10 * time.Minute
	if strings.HasPrefix(strings.ToLower(resp.Header.Get("Content-Type")), "image/") {
		ttl = 24 * time.Hour
	}
	for _, part := range strings.Split(strings.ToLower(resp.Header.Get("Cache-Control")), ",") {
		part = strings.TrimSpace(part)
		if part == "no-store" || part == "no-cache" || part == "private" {
			return 0
		}
		if strings.HasPrefix(part, "max-age=") {
			seconds, err := strconv.ParseInt(strings.Trim(strings.TrimPrefix(part, "max-age="), `"`), 10, 64)
			if err != nil || seconds <= 0 {
				return 0
			}
			if seconds < int64(ttl/time.Second) {
				ttl = time.Duration(seconds) * time.Second
			}
		}
	}
	return ttl
}

func (c *diskCache) read(path string, req *http.Request) *http.Response {
	c.mu.Lock()
	defer c.mu.Unlock()
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	r := bufio.NewReader(f)
	line, err := r.ReadSlice('\n')
	var e entry
	if err != nil || json.Unmarshal(line, &e) != nil || e.Expires <= time.Now().Unix() {
		return nil
	}
	body, err := io.ReadAll(io.LimitReader(r, maxBody+1))
	if err != nil || len(body) > maxBody {
		return nil
	}
	_ = os.Chtimes(path, time.Now(), time.Now())
	return &http.Response{Status: "200 OK", StatusCode: 200, Header: e.Header, Body: io.NopCloser(bytes.NewReader(body)), ContentLength: int64(len(body)), Request: req}
}

func (c *diskCache) write(path string, e entry, body []byte) {
	header, err := json.Marshal(e)
	if err != nil || len(header) > 4000 {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	now := time.Now()
	if c.lastPrune.IsZero() || now.Sub(c.lastPrune) >= 24*time.Hour {
		c.pruneExpired(now)
		c.lastPrune = now
	}
	f, err := os.CreateTemp(c.dir, ".partial-")
	if err != nil {
		return
	}
	temp := f.Name()
	defer os.Remove(temp)
	_, err = fmt.Fprintf(f, "%s\n", header)
	if err == nil {
		_, err = f.Write(body)
	}
	closeErr := f.Close()
	if err != nil || closeErr != nil {
		return
	}
	_ = os.Remove(path)
	if os.Rename(temp, path) != nil {
		return
	}
	files, err := os.ReadDir(c.dir)
	if err != nil {
		return
	}
	type file struct {
		path     string
		size     int64
		modified time.Time
	}
	var entries []file
	var total int64
	for _, item := range files {
		if !strings.HasSuffix(item.Name(), ".cache") {
			continue
		}
		info, err := item.Info()
		if err != nil {
			continue
		}
		total += info.Size()
		entries = append(entries, file{filepath.Join(c.dir, item.Name()), info.Size(), info.ModTime()})
	}
	if total <= maxDisk {
		return
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].modified.Before(entries[j].modified) })
	for _, item := range entries {
		if total <= maxDisk {
			break
		}
		if os.Remove(item.path) == nil {
			total -= item.size
		}
	}
}

// pruneExpired removes only expired entries with names generated by this cache.
// The caller holds c.mu.
func (c *diskCache) pruneExpired(now time.Time) {
	files, err := os.ReadDir(c.dir)
	if err != nil {
		return
	}
	for _, file := range files {
		name := file.Name()
		if !file.Type().IsRegular() || len(name) != 70 || !strings.HasSuffix(name, ".cache") {
			continue
		}
		if _, err := hex.DecodeString(strings.TrimSuffix(name, ".cache")); err != nil {
			continue
		}
		path := filepath.Join(c.dir, name)
		f, err := os.Open(path)
		if err != nil {
			continue
		}
		line, readErr := bufio.NewReader(f).ReadSlice('\n')
		_ = f.Close()
		var e entry
		if readErr == nil && json.Unmarshal(line, &e) == nil && e.Expires > 0 && e.Expires <= now.Unix() {
			_ = os.Remove(path)
		}
	}
}
