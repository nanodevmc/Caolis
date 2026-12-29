package model

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	caolis "github.com/nanodevmc/caolis"

	"github.com/nanodevmc/caolis/core/domain"
	"github.com/nanodevmc/caolis/core/online"
	"github.com/nanodevmc/caolis/windows/internal/app/streamcache"
)

var audioHTTP = func() *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.ResponseHeaderTimeout = 15 * time.Second
	return &http.Client{Transport: transport}
}()

// Public streams can fail during a transient connection error. Retry before
// advancing the queue, while still allowing a new selection to cancel the load.
func retryAudioOpen(ctx context.Context, open func() (*pcmSource, error)) (*pcmSource, error) {
	delays := [...]time.Duration{150 * time.Millisecond, 450 * time.Millisecond}
	for attempt := 0; ; attempt++ {
		source, err := open()
		var requestError *url.Error
		retry := errors.As(err, &requestError) || errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, io.EOF)
		if err == nil || !retry || attempt == len(delays) || ctx.Err() != nil {
			return source, err
		}
		timer := time.NewTimer(delays[attempt])
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil, ctx.Err()
		case <-timer.C:
		}
	}
}

type readCloser struct {
	io.Reader
	io.Closer
}

type progressReader struct {
	io.Reader
	timer *time.Timer
	idle  time.Duration
}

func (r *progressReader) Read(buf []byte) (int, error) {
	n, err := r.Reader.Read(buf)
	if n > 0 {
		r.timer.Reset(r.idle)
	}
	return n, err
}

// Cancel a stalled response while allowing a long download to keep progressing.
func copyAudio(dst io.Writer, src io.Reader, cancel context.CancelFunc, idle time.Duration) (int64, error) {
	timer := time.AfterFunc(idle, cancel)
	defer timer.Stop()
	reader := &progressReader{Reader: src, timer: timer, idle: idle}
	return io.Copy(dst, io.LimitReader(reader, streamcache.MaxBytes+1))
}

var errShortRemoteAudio = errors.New("remote audio is shorter than the minimum track duration")

var cachedAudioExtensions = []string{".mp3", ".wav", ".flac", ".ogg", ".oga", ".m4a", ".aac", ".wma", ".opus"}

// Cached and fully downloaded streams have a real decoded duration. Check it
// even when catalogue metadata claimed the file was a full track.
func openRemotePCM(path string) (*pcmSource, error) {
	source, err := OpenPCM(path)
	if err != nil {
		return nil, err
	}
	_, duration, _ := source.info()
	if duration < online.MinimumTrackSeconds {
		_ = source.decoder.Close()
		return nil, errShortRemoteAudio
	}
	return source, nil
}

func audioExtension(contentType, path string) string {
	kind, _, _ := mime.ParseMediaType(contentType)
	if ext := map[string]string{
		"audio/mpeg": ".mp3", "audio/mp3": ".mp3", "audio/x-mpeg": ".mp3",
		"audio/wav": ".wav", "audio/x-wav": ".wav", "audio/wave": ".wav",
		"audio/flac": ".flac", "audio/x-flac": ".flac",
		"audio/ogg": ".ogg", "application/ogg": ".ogg",
		"audio/mp4": ".m4a", "audio/x-m4a": ".m4a", "audio/aac": ".aac",
		"audio/x-ms-wma": ".wma", "audio/opus": ".opus",
	}[kind]; ext != "" {
		return ext
	}
	ext := strings.ToLower(filepath.Ext(path))
	if Contains(cachedAudioExtensions, ext) {
		return ext
	}
	return ""
}

func (m *Model) openTrack(ctx context.Context, t domain.Track, position float64) (*pcmSource, error) {
	started := time.Now()
	if t.Path != "" {
		return OpenPCM(t.Path)
	}
	if t.StreamURL == "" {
		return nil, errors.New("track has no playable stream")
	}
	if t.Preview || (t.DurationSeconds > 0 && t.DurationSeconds < online.MinimumTrackSeconds) {
		return nil, errShortRemoteAudio
	}
	dir := filepath.Join(m.Root, "audio-cache")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	hash := sha256.Sum256([]byte(t.StreamURL))
	key := hex.EncodeToString(hash[:])
	for _, ext := range cachedAudioExtensions {
		path := filepath.Join(dir, key+ext)
		if info, err := os.Stat(path); err == nil && info.Size() > 0 {
			source, err := openRemotePCM(path)
			if err == nil {
				return source, nil
			}
			_ = os.Remove(path)
			if errors.Is(err, errShortRemoteAudio) {
				return nil, err
			}
		}
	}
	uri := t.StreamURL
	if id, ok := online.ZaycevStreamID(uri); ok {
		var err error
		uri, err = m.Remote.ResolveZaycevStream(ctx, id)
		if err != nil {
			return nil, err
		}
		if elapsed := time.Since(started); elapsed >= 2*time.Second {
			log.Printf("audio resolve slow track=%q elapsed=%s", t.ID, elapsed.Round(time.Millisecond))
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
	req.Header.Set("User-Agent", caolis.BrowserUserAgent())
	if _, ok := online.ZaycevStreamID(t.StreamURL); ok {
		req.Header.Set("Referer", "https://zaycev.net/")
	}
	resp, err := audioHTTP.Do(req)
	if err != nil {
		cancel()
		return nil, err
	}
	if elapsed := time.Since(started); elapsed >= 2*time.Second {
		log.Printf("audio response slow track=%q elapsed=%s", t.ID, elapsed.Round(time.Millisecond))
	}
	fail := func(err error) (*pcmSource, error) {
		cancel()
		_ = resp.Body.Close()
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return fail(fmt.Errorf("audio server: HTTP %d", resp.StatusCode))
	}
	if resp.ContentLength > streamcache.MaxBytes {
		return fail(errors.New("audio exceeds cache size limit"))
	}
	ext := audioExtension(resp.Header.Get("Content-Type"), u.Path)
	body := io.ReadCloser(resp.Body)
	if ext == "" {
		reader := bufio.NewReader(resp.Body)
		timer := time.AfterFunc(20*time.Second, cancel)
		header, _ := reader.Peek(512)
		timer.Stop()
		ext = audioExtension(http.DetectContentType(header), "")
		body = readCloser{reader, resp.Body}
	}
	if ext == "" {
		return fail(fmt.Errorf("unsupported audio format: %s", resp.Header.Get("Content-Type")))
	}
	path := filepath.Join(dir, key+ext)
	// Unknown durations require a complete decode header before playback.
	if ext == ".mp3" && t.DurationSeconds >= online.MinimumTrackSeconds {
		stream, err := streamcache.New(body, cancel, dir, path)
		if err != nil {
			return nil, err
		}
		source, err := openStreamingPCM(stream, t.DurationSeconds)
		if err != nil {
			return nil, err
		}
		if position > 0 {
			if err := source.advanceStream(ctx, position); err != nil {
				_ = source.decoder.Close()
				return nil, err
			}
		}
		return source, nil
	}
	defer cancel()
	defer body.Close()
	f, err := os.CreateTemp(dir, "download-*.part")
	if err != nil {
		return nil, err
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	n, copyErr := copyAudio(f, body, cancel, 20*time.Second)
	closeErr := f.Close()
	if copyErr != nil {
		return nil, copyErr
	}
	if closeErr != nil {
		return nil, closeErr
	}
	if n == 0 || n > streamcache.MaxBytes {
		return nil, errors.New("empty or oversized audio")
	}
	if err := os.Rename(tmp, path); err != nil {
		if _, statErr := os.Stat(path); statErr != nil {
			return nil, err
		}
	}
	source, err := openRemotePCM(path)
	if err != nil {
		_ = os.Remove(path)
	}
	return source, err
}
