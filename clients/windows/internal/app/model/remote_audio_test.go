package model

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nanodevmc/caolis/core/domain"
)

// Generate silent PCM fixtures without opening any audio device.
func silentWav(seconds int) []byte {
	const rate = 8000
	data := make([]byte, 44+seconds*rate*2)
	copy(data, "RIFF")
	binary.LittleEndian.PutUint32(data[4:], uint32(len(data)-8))
	copy(data[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(data[16:], 16)
	binary.LittleEndian.PutUint16(data[20:], 1)
	binary.LittleEndian.PutUint16(data[22:], 1)
	binary.LittleEndian.PutUint32(data[24:], rate)
	binary.LittleEndian.PutUint32(data[28:], rate*2)
	binary.LittleEndian.PutUint16(data[32:], 2)
	binary.LittleEndian.PutUint16(data[34:], 16)
	copy(data[36:], "data")
	binary.LittleEndian.PutUint32(data[40:], uint32(len(data)-44))
	return data
}

func TestRemoteAudioValidatesDurationAndRepairsCache(t *testing.T) {
	short, full := silentWav(34), silentWav(35)
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		w.Header().Set("Content-Type", "audio/wav")
		if r.URL.Path == "/short" {
			_, _ = w.Write(short)
		} else {
			_, _ = w.Write(full)
		}
	}))
	defer server.Close()
	m := &Model{Root: t.TempDir()}
	ctx := context.Background()
	for _, duration := range []int{0, 180} {
		_, err := m.openTrack(ctx, domain.Track{StreamURL: server.URL + "/short", DurationSeconds: duration}, 0)
		if !errors.Is(err, errShortRemoteAudio) {
			t.Fatalf("duration %d: short stream accepted: %v", duration, err)
		}
	}
	before := requests.Load()
	_, err := m.openTrack(ctx, domain.Track{StreamURL: server.URL + "/short", DurationSeconds: 34}, 0)
	if !errors.Is(err, errShortRemoteAudio) || requests.Load() != before {
		t.Fatalf("short metadata was not rejected before download: %v", err)
	}
	track := domain.Track{StreamURL: server.URL + "/full"}
	for i := 0; i < 2; i++ {
		source, err := m.openTrack(ctx, track, 0)
		if err != nil {
			t.Fatal(err)
		}
		_ = source.decoder.Close()
	}
	if requests.Load() != before+1 {
		t.Fatal("complete audio was not reused from cache")
	}
	hash := sha256.Sum256([]byte(track.StreamURL))
	path := filepath.Join(m.Root, "audio-cache", hex.EncodeToString(hash[:])+".wav")
	if err := os.WriteFile(path, []byte("corrupt"), 0600); err != nil {
		t.Fatal(err)
	}
	source, err := m.openTrack(ctx, track, 0)
	if err != nil {
		t.Fatal(err)
	}
	_ = source.decoder.Close()
	if requests.Load() != before+2 {
		t.Fatal("corrupt cache was not replaced")
	}
}

func TestRetryAudioOpenRecoversFromEmptyPlaybackResponse(t *testing.T) {
	requests := 0
	source, err := retryAudioOpen(context.Background(), func() (*pcmSource, error) {
		requests++
		if requests == 1 {
			return nil, fmt.Errorf("Zaycev playback URL response: %w", io.EOF)
		}
		return &pcmSource{}, nil
	})
	if err != nil || source == nil || requests != 2 {
		t.Fatalf("requests=%d source=%v err=%v", requests, source, err)
	}
}

func TestAudioCopyCancelsStalledResponse(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	reader, writer := io.Pipe()
	defer reader.Close()
	defer writer.Close()
	go func() {
		<-ctx.Done()
		_ = writer.CloseWithError(ctx.Err())
	}()
	_, err := copyAudio(io.Discard, reader, cancel, 30*time.Millisecond)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("stalled response was not cancelled: %v", err)
	}
}

func TestStreamingShortAudioIsNotPublished(t *testing.T) {
	path := filepath.Join(t.TempDir(), "short.wav")
	if err := os.WriteFile(path, silentWav(1), 0600); err != nil {
		t.Fatal(err)
	}
	source, err := OpenPCM(path)
	if err != nil {
		t.Fatal(err)
	}
	defer source.decoder.Close()
	cache := &fakeNetworkStream{complete: true}
	source.network = cache
	source.length = 180 * SampleRate // Incorrect catalogue metadata.
	_, err = io.Copy(io.Discard, source)
	if !errors.Is(err, errShortRemoteAudio) || cache.complete || !cache.aborted {
		t.Fatalf("short stream was accepted: err=%v cache=%+v", err, cache)
	}
}

func TestAudioExtensionSupportsContainerTypes(t *testing.T) {
	for _, tc := range []struct{ mime, path, want string }{
		{"audio/mp4; codecs=mp4a.40.2", "", ".m4a"},
		{"audio/aac", "", ".aac"}, {"audio/x-ms-wma", "", ".wma"},
		{"audio/opus", "", ".opus"}, {"", "TRACK.M4A", ".m4a"},
		{"text/html", "page", ""},
	} {
		if got := audioExtension(tc.mime, tc.path); got != tc.want {
			t.Errorf("%q %q: got %q want %q", tc.mime, tc.path, got, tc.want)
		}
	}
}
