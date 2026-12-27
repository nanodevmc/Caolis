package domain

import "strings"

// TrackSearchTitle removes balanced bracketed annotations for metadata searches.
// An entirely bracketed title is kept so the query never becomes empty.
func TrackSearchTitle(title string) string {
	clean, _ := TrackTitleParts(title)
	return clean
}

// TrackTitleParts keeps annotations separate from the title without changing
// the original track metadata. Unbalanced brackets remain part of the title.
func TrackTitleParts(title string) (string, []string) {
	if !strings.ContainsAny(title, "([（［") {
		return strings.TrimSpace(title), nil
	}
	runes := []rune(strings.TrimSpace(title))
	var out, closing []rune
	var annotations []string
	start := 0
	for i, r := range runes {
		var end rune
		switch r {
		case '(':
			end = ')'
		case '[':
			end = ']'
		case '（':
			end = '）'
		case '［':
			end = '］'
		}
		if end != 0 {
			if len(closing) == 0 {
				start = i
			}
			closing = append(closing, end)
			continue
		}
		if len(closing) > 0 {
			if r == closing[len(closing)-1] {
				closing = closing[:len(closing)-1]
				if len(closing) == 0 {
					if annotation := strings.TrimSpace(string(runes[start+1 : i])); annotation != "" {
						annotations = append(annotations, annotation)
					}
					out = append(out, ' ')
				}
			}
			continue
		}
		out = append(out, r)
	}
	if len(closing) > 0 {
		out = append(out, runes[start:]...)
	}
	clean := strings.Join(strings.Fields(string(out)), " ")
	if clean == "" {
		return strings.TrimSpace(title), nil
	}
	return clean, annotations
}
