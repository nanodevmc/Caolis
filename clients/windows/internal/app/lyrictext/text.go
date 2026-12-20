package lyrictext

import (
	"strings"
	"unicode"
)

func Prefix(text string, count int) string {
	if count <= 0 {
		return ""
	}
	for i := range text {
		if count == 0 {
			return text[:i]
		}
		count--
	}
	return text
}

// Approximate Segoe UI advances in thousandths of an em. Leave room for
// font differences so the final single-line GDI draw does not clip words.
func RuneWidth(r rune) int {
	switch {
	case unicode.Is(unicode.Mn, r):
		return 0
	case unicode.IsSpace(r):
		return 380
	case strings.ContainsRune("ilI.,'!:;|`", r):
		return 360
	case strings.ContainsRune("MWЖШЩЮ@%", r):
		return 1000
	case r >= 0x2e80:
		return 1050
	case unicode.IsUpper(r):
		return 760
	default:
		return 660
	}
}
