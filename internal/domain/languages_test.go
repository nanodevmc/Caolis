package domain

import "testing"

func TestLanguageNamesAndKeys(t *testing.T) {
	for _, value := range []string{"ru", "rus", "Russian", "Русский", "ru-RU", "rus/eng"} {
		if got := LanguageKey(value); got != "russian" {
			t.Errorf("LanguageKey(%q) = %q", value, got)
		}
		if got := LanguageName(value, "ru"); got != "Русский" {
			t.Errorf("LanguageName(%q, ru) = %q", value, got)
		}
	}
	for _, value := range []string{"", "und", "unknown", "mul", "zxx", "und-Latn", "unknown language", "mul/eng"} {
		if got := LanguageKey(value); got != "" {
			t.Errorf("unknown language %q became %q", value, got)
		}
	}
	if got := LanguageName("Occitan", "en"); got != "Occitan" {
		t.Fatalf("unrecognised provider name was lost: %q", got)
	}
}
