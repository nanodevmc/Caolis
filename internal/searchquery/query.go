// Package searchquery parses the field filters shared by catalog searches.
package searchquery

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/nanodevmc/caolis/internal/domain"
)

var fields = regexp.MustCompile(`(?i)(^|\s)(author|song|автор|песня):`)

// Query keeps ordinary search text separate from explicit metadata filters.
type Query struct {
	Text, Author, Song string
	HasAuthor, HasSong bool
}

func Parse(input string) Query {
	matches := fields.FindAllStringSubmatchIndex(input, -1)
	if len(matches) == 0 {
		return Query{Text: strings.TrimSpace(input)}
	}
	q := Query{Text: strings.TrimSpace(input[:matches[0][0]])}
	for i, match := range matches {
		end := len(input)
		if i+1 < len(matches) {
			end = matches[i+1][0]
		}
		value := strings.TrimSpace(input[match[1]:end])
		var field, rest string
		if strings.HasPrefix(value, "(") {
			value = value[1:]
			if close := strings.IndexByte(value, ')'); close >= 0 {
				field, rest = value[:close], value[close+1:]
			} else {
				field = value
			}
		} else if parts := strings.Fields(value); len(parts) > 0 {
			field = parts[0]
			rest = strings.TrimSpace(strings.TrimPrefix(value, field))
		}
		name := strings.ToLower(input[match[4]:match[5]])
		if name == "author" || name == "автор" {
			q.HasAuthor, q.Author = true, strings.TrimSpace(field)
		} else {
			q.HasSong, q.Song = true, strings.TrimSpace(field)
		}
		q.Text = strings.TrimSpace(q.Text + " " + rest)
	}
	q.Text = strings.Join(strings.Fields(q.Text), " ")
	return q
}

func Normalize(s string) string {
	var b strings.Builder
	space := false
	for _, r := range strings.ToLower(s) {
		if r == 'ё' {
			r = 'е'
		}
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			if space && b.Len() > 0 {
				b.WriteByte(' ')
			}
			b.WriteRune(r)
			space = false
		} else {
			space = true
		}
	}
	return b.String()
}

func (q Query) Valid() bool {
	return (!q.HasAuthor || Normalize(q.Author) != "") && (!q.HasSong || Normalize(q.Song) != "")
}

func (q Query) MatchesFields(t domain.Track) bool {
	if !q.Valid() {
		return false
	}
	if q.HasAuthor {
		want, found := Normalize(q.Author), false
		for _, name := range domain.ArtistNames(t) {
			if Normalize(name) == want {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return !q.HasSong || strings.Contains(Normalize(t.Title), Normalize(q.Song))
}

func (q Query) RemoteText() string {
	return strings.TrimSpace(strings.Join([]string{q.Author, q.Song, q.Text}, " "))
}
