package main

import (
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/nanodevmc/caolis/internal/domain"
)

type artworkFlight struct {
	done chan struct{}
	url  string
}

var localArtworkFlights sync.Map
var localArtworkSlots = make(chan struct{}, 3)

// FindLocalArtwork resolves visible local tracks on demand and caches the image.
func (s *AppService) FindLocalArtwork(id string) string {
	track, ok := s.catalog.Get(id)
	if !ok || track.Source != "local" || s.artCache == "" {
		return ""
	}
	if track.ArtworkURL != "" {
		return track.ArtworkURL
	}
	if len(id) != 32 {
		return ""
	}
	for _, r := range id {
		if !(r >= '0' && r <= '9' || r >= 'a' && r <= 'f') {
			return ""
		}
	}
	flight := &artworkFlight{done: make(chan struct{})}
	actual, loaded := localArtworkFlights.LoadOrStore(id, flight)
	if loaded {
		existing := actual.(*artworkFlight)
		<-existing.done
		return existing.url
	}
	defer func() { close(flight.done); localArtworkFlights.Delete(id) }()
	for mime, ext := range map[string]string{"image/jpeg": ".jpg", "image/png": ".png", "image/webp": ".webp", "image/gif": ".gif"} {
		path := filepath.Join(s.artCache, id+ext)
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() && info.Size() > 0 {
			s.catalog.Update(id, func(t *domain.Track) { t.ArtworkPath, t.ArtworkType, t.ArtworkURL = path, mime, "/art/"+id })
			flight.url = "/art/" + id
			return flight.url
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	select {
	case localArtworkSlots <- struct{}{}:
		defer func() { <-localArtworkSlots }()
	case <-ctx.Done():
		return ""
	}
	address := s.online.LookupArtwork(ctx, track.Title, track.Artist, track.Album)
	if !safeProviderURL(address) {
		return ""
	}
	client := &http.Client{Timeout: 8 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 5 || !safeProviderURL(req.URL.String()) {
			return http.ErrUseLastResponse
		}
		return nil
	}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return ""
	}
	resp, err := client.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ""
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, (3<<20)+1))
	if err != nil || len(data) == 0 || len(data) > 3<<20 {
		return ""
	}
	mime := http.DetectContentType(data)
	if mime != "image/jpeg" && mime != "image/png" && mime != "image/webp" && mime != "image/gif" {
		return ""
	}
	track.Artwork, track.ArtworkType = data, mime
	s.cacheArtwork(&track)
	if track.ArtworkURL == "" {
		return ""
	}
	if _, ok := s.catalog.Update(id, func(t *domain.Track) {
		t.ArtworkPath, t.ArtworkType, t.ArtworkURL = track.ArtworkPath, track.ArtworkType, track.ArtworkURL
	}); ok {
		flight.url = track.ArtworkURL
	}
	return flight.url
}
