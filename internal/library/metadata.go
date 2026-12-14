package library

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/dhowden/tag"
	"github.com/nanodevmc/caolis/internal/domain"
)

const maxEmbeddedArtworkBytes = 3 << 20

func readMetadata(track domain.Track) domain.Track {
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
	if picture := metadata.Picture(); picture != nil && len(picture.Data) > 0 && len(picture.Data) <= maxEmbeddedArtworkBytes {
		mime := strings.ToLower(strings.TrimSpace(picture.MIMEType))
		switch mime {
		case "image/jpeg", "image/png", "image/webp", "image/gif":
			track.Artwork = append([]byte(nil), picture.Data...)
			track.ArtworkType = mime
		default:
			if ext := strings.ToLower(filepath.Ext(picture.Ext)); ext == ".jpg" || ext == ".jpeg" {
				track.Artwork = append([]byte(nil), picture.Data...)
				track.ArtworkType = "image/jpeg"
			}
		}
	}
	return track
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
	value = strings.TrimSpace(strings.ToLower(value))
	parts := strings.FieldsFunc(value, func(r rune) bool { return r == '/' || r == ',' || r == ';' || r == ' ' })
	if len(parts) == 0 {
		return ""
	}
	value = parts[0]
	switch value {
	case "eng", "en", "english":
		return "English"
	case "rus", "ru", "russian":
		return "Russian"
	case "ukr", "uk", "ukrainian":
		return "Ukrainian"
	case "spa", "es", "spanish":
		return "Spanish"
	case "fra", "fre", "fr", "french":
		return "French"
	case "deu", "ger", "de", "german":
		return "German"
	case "ita", "it", "italian":
		return "Italian"
	case "por", "pt", "portuguese":
		return "Portuguese"
	case "jpn", "ja", "japanese":
		return "Japanese"
	case "kor", "ko", "korean":
		return "Korean"
	case "zho", "chi", "zh", "chinese":
		return "Chinese"
	case "ara", "ar", "arabic":
		return "Arabic"
	case "hin", "hi", "hindi":
		return "Hindi"
	case "pol", "pl", "polish":
		return "Polish"
	case "tur", "tr", "turkish":
		return "Turkish"
	default:
		return ""
	}
}
