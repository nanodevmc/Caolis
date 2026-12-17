package main

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/internal/online"
)

var audioHTTP = func() *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.ResponseHeaderTimeout = 15 * time.Second
	return &http.Client{Transport: transport}
}()

type readCloser struct {
	io.Reader
	io.Closer
}

func audioExtension(contentType, path string) string {
	kind, _, _ := mime.ParseMediaType(contentType)
	if ext := map[string]string{
		"audio/mpeg": ".mp3", "audio/mp3": ".mp3", "audio/x-mpeg": ".mp3",
		"audio/wav": ".wav", "audio/x-wav": ".wav", "audio/wave": ".wav",
		"audio/flac": ".flac", "audio/x-flac": ".flac",
		"audio/ogg": ".ogg", "application/ogg": ".ogg",
	}[kind]; ext != "" {
		return ext
	}
	ext := strings.ToLower(filepath.Ext(path))
	if contains([]string{".mp3", ".wav", ".flac", ".ogg", ".oga"}, ext) {
		return ext
	}
	return ""
}

func (m *model) openTrack(ctx context.Context, t domain.Track, position float64) (*pcmSource, error) {
	if t.Path != "" {
		return openPCM(t.Path)
	}
	if t.StreamURL == "" {
		return nil, errors.New("track has no playable stream")
	}
	dir := filepath.Join(m.root, "audio-cache")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	hash := sha256.Sum256([]byte(t.StreamURL))
	key := hex.EncodeToString(hash[:])
	for _, ext := range []string{".mp3", ".wav", ".flac", ".ogg", ".oga"} {
		path := filepath.Join(dir, key+ext)
		if info, err := os.Stat(path); err == nil && info.Size() > 0 {
			return openPCM(path)
		}
	}
	uri := t.StreamURL
	if id, ok := online.ZaycevStreamID(uri); ok {
		var err error
		uri, err = m.remote.ResolveZaycevStream(ctx, id)
		if err != nil {
			return nil, err
		}
	}
	u, err := url.Parse(uri)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || u.User != nil {
		return nil, errors.New("invalid audio stream URL")
	}
	requestCtx, cancel := context.WithCancel(ctx)
	req, err := http.NewRequestWithContext(requestCtx, http.MethodGet, uri, nil)
	if err != nil {
		cancel()
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; Caolis/0.1)")
	if _, ok := online.ZaycevStreamID(t.StreamURL); ok {
		req.Header.Set("Referer", "https://zaycev.net/")
	}
	resp, err := audioHTTP.Do(req)
	if err != nil {
		cancel()
		return nil, err
	}
	fail := func(err error) (*pcmSource, error) {
		cancel()
		_ = resp.Body.Close()
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return fail(fmt.Errorf("audio server: HTTP %d", resp.StatusCode))
	}
	if resp.ContentLength > maxAudioBytes {
		return fail(errors.New("audio exceeds cache size limit"))
	}
	ext := audioExtension(resp.Header.Get("Content-Type"), u.Path)
	body := io.ReadCloser(resp.Body)
	if ext == "" {
		reader := bufio.NewReader(resp.Body)
		header, _ := reader.Peek(512)
		ext = audioExtension(http.DetectContentType(header), "")
		body = readCloser{reader, resp.Body}
	}
	if ext == "" {
		return fail(fmt.Errorf("unsupported audio format: %s", resp.Header.Get("Content-Type")))
	}
	path := filepath.Join(dir, key+ext)
	if ext == ".mp3" && position <= 0 {
		stream, err := newCachedStream(body, cancel, dir, path)
		if err != nil {
			return nil, err
		}
		return openStreamingPCM(stream, t.DurationSeconds)
	}
	defer cancel()
	defer body.Close()
	f, err := os.CreateTemp(dir, "download-*.part")
	if err != nil {
		return nil, err
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	n, copyErr := io.Copy(f, io.LimitReader(body, maxAudioBytes+1))
	closeErr := f.Close()
	if copyErr != nil {
		return nil, copyErr
	}
	if closeErr != nil {
		return nil, closeErr
	}
	if n == 0 || n > maxAudioBytes {
		return nil, errors.New("empty or oversized audio")
	}
	if err := os.Rename(tmp, path); err != nil {
		if _, statErr := os.Stat(path); statErr != nil {
			return nil, err
		}
	}
	return openPCM(path)
}
