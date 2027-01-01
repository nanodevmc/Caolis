package domain

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/unicode/norm"
)

// MetadataKey is used for matching, never for displaying a name.
func MetadataKey(value string) string {
	return strings.Map(func(r rune) rune {
		if !unicode.IsLetter(r) && !unicode.IsNumber(r) {
			return -1
		}
		r = unicode.ToLower(r)
		if r == 'ё' {
			return 'е'
		}
		return r
	}, norm.NFKC.String(value))
}

// CleanTrackMetadata repairs reversible UTF-8 misdecoding only when the
// recovered text is clearly Cyrillic. Other scripts are left untouched.
func CleanTrackMetadata(t Track) Track {
	t.Title = repairMetadata(t.Title)
	t.Artist = repairMetadata(t.Artist)
	t.Album = repairMetadata(t.Album)
	if len(t.Artists) > 0 {
		names := make([]string, len(t.Artists))
		for i, name := range t.Artists {
			names[i] = repairMetadata(name)
		}
		t.Artists = names
	}
	return CleanTrackArtists(t)
}

func repairMetadata(value string) string {
	if value == "" || !utf8.ValidString(value) {
		return value
	}
	// Common misdecodings of UTF-8 include Latin, Cyrillic and GBK glyphs.
	suspicious := false
	for _, r := range value {
		if unicode.Is(unicode.Han, r) || r == 'Р' || r == 'С' ||
			r == 'Ð' || r == 'Ñ' || r == 'Ã' || r == 'Â' {
			suspicious = true
			break
		}
	}
	if !suspicious {
		return value
	}
	for _, codec := range []encoding.Encoding{charmap.Windows1251, charmap.Windows1252, simplifiedchinese.GBK} {
		raw, err := codec.NewEncoder().String(value)
		if err != nil || !utf8.ValidString(raw) || raw == value {
			continue
		}
		letters, cyrillic, valid := 0, 0, true
		for _, r := range raw {
			if r == unicode.ReplacementChar || unicode.IsControl(r) {
				valid = false
				break
			}
			if unicode.IsLetter(r) {
				letters++
				if unicode.Is(unicode.Cyrillic, r) {
					cyrillic++
				}
			}
		}
		if valid && cyrillic >= 3 && cyrillic*4 >= letters*3 {
			return raw
		}
	}
	return value
}
