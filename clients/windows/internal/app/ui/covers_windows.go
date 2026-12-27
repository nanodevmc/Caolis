//go:build windows

package ui

import (
	"context"
	"fmt"
	"image"
	"net/http"
	"os"
	"time"

	"github.com/lxn/walk"
	"github.com/nanodevmc/caolis/internal/library"
	"github.com/nanodevmc/caolis/internal/netcache"
	"github.com/nanodevmc/caolis/windows/internal/app/artwork"
)

// Bitmap creation and eviction stay on the window thread. Only file/network
// reads and image decoding run in the background.
func (r *Renderer) art(id string, size, radius int) *walk.Bitmap {
	if r.closed {
		return nil
	}
	key := fmt.Sprintf("%s|%d|%d", id, size, radius)
	if b := r.images[key]; b != nil {
		r.tick++
		r.used[key] = r.tick
		return b
	}
	if r.find == nil || r.post == nil || r.pending[key] || len(r.pending) >= 256 {
		return nil
	}
	if failed, ok := r.failed[key]; ok && time.Since(failed) < time.Minute {
		return nil
	}
	data, ok := r.find(id)
	if !ok {
		return nil
	}
	r.pending[key] = true
	lookup := r.Lookup
	go func(a ArtData) {
		select {
		case r.workers <- struct{}{}:
		case <-r.ctx.Done():
			return
		}
		defer func() { <-r.workers }()
		ctx, cancel := context.WithTimeout(r.ctx, 12*time.Second)
		defer cancel()
		raw := a.Data
		if len(raw) == 0 && a.Embedded != "" {
			raw, _ = library.ReadEmbeddedArtwork(a.Embedded)
		}
		if len(raw) == 0 && a.Path != "" {
			if f, err := os.Open(a.Path); err == nil {
				raw, _ = artwork.Read(f)
				_ = f.Close()
			}
		}
		if len(raw) == 0 && a.Url == "" && a.Title != "" && lookup != nil {
			a.Url = lookup(ctx, a.Title, a.Artist, a.Album)
		}
		if len(raw) == 0 && a.Url != "" {
			raw = coverDownload(ctx, a.Url)
		}
		var decoded image.Image
		if ctx.Err() == nil {
			decoded = artwork.Decode(raw)
		}
		if decoded != nil && size >= 300 && min(decoded.Bounds().Dx(), decoded.Bounds().Dy()) < size && lookup != nil && a.Title != "" && a.Artist != "" {
			if url := lookup(ctx, a.Title, a.Artist, a.Album); url != "" && url != a.Url {
				if better := artwork.Decode(coverDownload(ctx, url)); better != nil && min(better.Bounds().Dx(), better.Bounds().Dy()) > min(decoded.Bounds().Dx(), decoded.Bounds().Dy()) {
					decoded = better
				}
			}
		}
		if decoded != nil {
			decoded = artwork.CoverImage(decoded, size, radius)
		}
		if r.ctx.Err() != nil {
			return
		}
		r.post(func() {
			if r.closed {
				return
			}
			delete(r.pending, key)
			if decoded == nil {
				r.failCover(key)
				return
			}
			b, err := walk.NewBitmapFromImage(decoded)
			if err != nil {
				r.failCover(key)
				return
			}
			if len(r.images) >= 128 {
				old := ""
				age := ^uint64(0)
				for k := range r.images {
					if r.used[k] < age {
						old, age = k, r.used[k]
					}
				}
				if prior := r.images[old]; prior != nil {
					prior.Dispose()
				}
				delete(r.images, old)
				delete(r.used, old)
			}
			r.tick++
			r.used[key] = r.tick
			r.images[key] = b
			if r.changed != nil {
				r.changed()
			}
		})
	}(data)
	return nil
}
func (r *Renderer) failCover(key string) {
	if len(r.failed) >= 256 {
		for k := range r.failed {
			delete(r.failed, k)
			break
		}
	}
	r.failed[key] = time.Now()
}
func coverDownload(ctx context.Context, url string) []byte {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil
	}
	resp, err := netcache.NewClient(12 * time.Second).Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil
	}
	data, _ := artwork.Read(resp.Body)
	return data
}
