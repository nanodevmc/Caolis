package domain

import (
	"strings"
	"unicode"
)

type languageNames struct {
	english, russian, aliases string
}

var languages = []languageNames{
	{"English", "Английский", "en eng"}, {"Russian", "Русский", "ru rus"},
	{"Ukrainian", "Украинский", "uk ukr"}, {"Spanish", "Испанский", "es spa"},
	{"French", "Французский", "fr fra fre"}, {"German", "Немецкий", "de deu ger"},
	{"Italian", "Итальянский", "it ita"}, {"Portuguese", "Португальский", "pt por"},
	{"Japanese", "Японский", "ja jpn"}, {"Korean", "Корейский", "ko kor"},
	{"Chinese", "Китайский", "zh zho chi"}, {"Arabic", "Арабский", "ar ara"},
	{"Hindi", "Хинди", "hi hin"}, {"Polish", "Польский", "pl pol"}, {"Turkish", "Турецкий", "tr tur"},
	{"Dutch", "Нидерландский", "nl nld dut"}, {"Greek", "Греческий", "el ell gre"},
	{"Hebrew", "Иврит", "he heb"}, {"Persian", "Персидский", "fa fas per"},
	{"Swedish", "Шведский", "sv swe"}, {"Finnish", "Финский", "fi fin"},
	{"Norwegian", "Норвежский", "no nor"}, {"Danish", "Датский", "da dan"},
	{"Czech", "Чешский", "cs ces cze"}, {"Romanian", "Румынский", "ro ron rum"},
	{"Hungarian", "Венгерский", "hu hun"}, {"Indonesian", "Индонезийский", "id ind"},
	{"Vietnamese", "Вьетнамский", "vi vie"}, {"Thai", "Тайский", "th tha"},
	{"Bengali", "Бенгальский", "bn ben"}, {"Punjabi", "Панджаби", "pa pan"},
	{"Kazakh", "Казахский", "kk kaz"}, {"Belarusian", "Белорусский", "be bel"},
}

var languageIndex = func() map[string]languageNames {
	index := make(map[string]languageNames)
	for _, lang := range languages {
		for _, alias := range strings.Fields(lang.aliases + " " + lang.english + " " + lang.russian) {
			index[strings.ToLower(alias)] = lang
		}
	}
	return index
}()

func languageToken(value string) string {
	parts := strings.FieldsFunc(strings.ToLower(value), func(r rune) bool {
		return r == '/' || r == ',' || r == ';' || r == '_' || unicode.IsSpace(r)
	})
	if len(parts) == 0 {
		return ""
	}
	key := parts[0]
	if base, _, ok := strings.Cut(key, "-"); ok && len(base) >= 2 && len(base) <= 3 {
		key = base
	}
	return key
}

// KnownLanguageName resolves common ISO tags and names in the requested locale.
func KnownLanguageName(value, locale string) (string, bool) {
	key := languageToken(value)
	switch key {
	case "und", "unknown", "mul", "zxx":
		return "", false
	}
	if lang, ok := languageIndex[key]; ok {
		if locale == "ru" {
			return lang.russian, true
		}
		return lang.english, true
	}
	return "", false
}

// LanguageName preserves unknown provider names for display.
func LanguageName(value, locale string) string {
	if name, ok := KnownLanguageName(value, locale); ok {
		return name
	}
	value = strings.TrimSpace(value)
	switch languageToken(value) {
	case "und", "unknown", "mul", "zxx":
		return ""
	}
	return value
}

func LanguageKey(value string) string {
	return strings.ToLower(LanguageName(value, "en"))
}
