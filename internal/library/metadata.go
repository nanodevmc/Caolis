package library

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/dhowden/tag"
	"github.com/nanodevmc/caolis/internal/domain"
)

const maxEmbeddedArtworkBytes = 3 << 20

func readMetadata(track domain.Track, retainArtwork bool) domain.Track {
	file, err := os.Open(track.Path)
	if err != nil {
		return track
	}
	defer file.Close()

	metadata, err := tag.ReadFrom(file)
	if err != nil {
		return track
	}
	if value := strings.TrimSpace(metadata.Title()); value != "" {
		track.Title = value
	}
	if value := strings.TrimSpace(metadata.Artist()); value != "" {
		track.Artist = value
	}
	if value := strings.TrimSpace(metadata.Album()); value != "" {
		track.Album = value
	}
	if value := strings.TrimSpace(metadata.Genre()); value != "" {
		track.Genre = value
	}
	track.Language = languageFromRaw(metadata.Raw())
	if data, mime := embeddedPicture(metadata); len(data) > 0 {
		track.ArtworkType = mime
		if retainArtwork {
			track.Artwork = append([]byte(nil), data...)
		}
	}
	return track
}

func embeddedPicture(metadata tag.Metadata) ([]byte, string) {
	picture := metadata.Picture()
	if picture == nil || len(picture.Data) == 0 || len(picture.Data) > maxEmbeddedArtworkBytes {
		return nil, ""
	}
	mime := strings.ToLower(strings.TrimSpace(picture.MIMEType))
	switch mime {
	case "image/jpeg", "image/png", "image/webp", "image/gif":
		return picture.Data, mime
	}
	if ext := strings.ToLower(filepath.Ext(picture.Ext)); ext == ".jpg" || ext == ".jpeg" {
		return picture.Data, "image/jpeg"
	}
	return nil, ""
}

// ReadEmbeddedArtwork loads a local cover on demand without retaining every
// cover in the library index.
func ReadEmbeddedArtwork(path string) ([]byte, string) {
	f, err := os.Open(path)
	if err != nil {
		return nil, ""
	}
	defer f.Close()
	metadata, err := tag.ReadFrom(f)
	if err != nil {
		return nil, ""
	}
	return embeddedPicture(metadata)
}

func languageFromRaw(raw map[string]interface{}) string {
	for key, value := range raw {
		if !strings.EqualFold(key, "TLAN") && !strings.EqualFold(key, "LANGUAGE") {
			continue
		}
		language, ok := value.(string)
		if !ok {
			continue
		}
		if language = normalizeLanguage(language); language != "" {
			return language
		}
	}
	return ""
}

func normalizeLanguage(value string) string {
	name, _ := domain.KnownLanguageName(value, "en")
	return name
}
