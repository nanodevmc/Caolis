package localize

import (
	"strings"
	"testing"
	"unicode"
)

func TestRussianInterfaceTranslationsContainCyrillic(t *testing.T) {
	for key, pair := range Entries() {
		if key == "en" {
			continue // Language names remain recognizable when choosing a locale.
		}
		if !strings.ContainsFunc(pair[1], func(r rune) bool { return unicode.Is(unicode.Cyrillic, r) }) {
			t.Errorf("Russian translation %q has no Cyrillic text: %q", key, pair[1])
		}
	}
}
