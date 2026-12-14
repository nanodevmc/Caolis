package library

import (
	"bytes"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// MediaHandler serves indexed local audio with HTTP range support. The embed
// handler remains responsible for the app's frontend and other bundled files.
type MediaHandler struct {
	fallback http.Handler
	catalog  *Catalog
}

func NewMediaHandler(fallback http.Handler, catalog *Catalog) *MediaHandler {
	return &MediaHandler{fallback: fallback, catalog: catalog}
}

func (h *MediaHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	const artworkPrefix = "/art/"
	if strings.HasPrefix(r.URL.Path, artworkPrefix) {
		id := strings.TrimPrefix(r.URL.Path, artworkPrefix)
		if id == "" || strings.ContainsAny(id, "/\\") {
			http.NotFound(w, r)
			return
		}
		track, ok := h.catalog.Get(id)
		if !ok {
			http.NotFound(w, r)
			return
		}
		if track.ArtworkPath != "" {
			file, err := os.Open(track.ArtworkPath)
			if err == nil {
				defer file.Close()
				if info, statErr := file.Stat(); statErr == nil {
					w.Header().Set("Content-Type", track.ArtworkType)
					http.ServeContent(w, r, filepath.Base(track.ArtworkPath), info.ModTime(), file)
					return
				}
			}
		}
		if len(track.Artwork) > 0 {
			w.Header().Set("Content-Type", track.ArtworkType)
			http.ServeContent(w, r, "cover", track.AddedAt, bytes.NewReader(track.Artwork))
			return
		}
		http.NotFound(w, r)
		return
	}

	const prefix = "/media/"
	if !strings.HasPrefix(r.URL.Path, prefix) {
		h.fallback.ServeHTTP(w, r)
		return
	}
	id := strings.TrimPrefix(r.URL.Path, prefix)
	if id == "" || strings.ContainsAny(id, "/\\") {
		http.NotFound(w, r)
		return
	}
	track, ok := h.catalog.Get(id)
	if !ok || track.Path == "" {
		http.NotFound(w, r)
		return
	}
	file, err := os.Open(track.Path)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if contentType := mimeTypeFor(filepath.Ext(track.Path)); contentType != "" {
		w.Header().Set("Content-Type", contentType)
	}
	w.Header().Set("Cache-Control", "no-store")
	http.ServeContent(w, r, filepath.Base(track.Path), info.ModTime(), file)
}

func mimeTypeFor(extension string) string {
	if mediaType := map[string]string{
		".aac":  "audio/aac",
		".aif":  "audio/aiff",
		".aiff": "audio/aiff",
		".flac": "audio/flac",
		".m4a":  "audio/mp4",
		".mp3":  "audio/mpeg",
		".ogg":  "audio/ogg",
		".opus": "audio/ogg",
		".wav":  "audio/wav",
		".wma":  "audio/x-ms-wma",
	}[strings.ToLower(extension)]; mediaType != "" {
		return mediaType
	}
	return "application/octet-stream"
}
