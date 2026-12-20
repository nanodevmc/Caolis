package lyrictext

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/nanodevmc/caolis/internal/lyrics"
)

type Line struct {
	At   float64
	Text string
}

var timeTag = regexp.MustCompile(`\[(\d{1,3}):(\d{2})(?:[.:](\d{1,3}))?\]`)

const (
	MaxBytes = 256 << 10
	MaxLines = 4096
)

func clipLyricText(s string, limit int) string {
	if len(s) <= limit {
		return s
	}
	for limit > 0 && !utf8.RuneStart(s[limit]) {
		limit--
	}
	return s[:limit]
}

func Parse(record *lyrics.Record) []Line {
	if record == nil {
		return nil
	}
	plain := func() []Line {
		text := record.PlainLyrics
		if strings.TrimSpace(text) == "" {
			text = record.SyncedLyrics
		}
		text = clipLyricText(text, MaxBytes)
		if strings.TrimSpace(text) == "" {
			return nil
		}
		var result []Line
		for _, line := range strings.SplitN(text, "\n", MaxLines+1) {
			if len(result) == MaxLines {
				break
			}
			result = append(result, Line{-1, strings.TrimSpace(line)})
		}
		return result
	}
	if strings.TrimSpace(record.SyncedLyrics) == "" {
		return plain()
	}
	var result []Line
	remaining := MaxBytes
	for _, line := range strings.SplitN(clipLyricText(record.SyncedLyrics, MaxBytes), "\n", MaxLines+1) {
		if len(result) >= MaxLines || remaining <= 0 {
			break
		}
		tags := timeTag.FindAllStringSubmatch(line, MaxLines-len(result))
		if len(tags) == 0 {
			continue
		}
		text := strings.TrimSpace(timeTag.ReplaceAllString(line, ""))
		for _, tag := range tags {
			if remaining <= 0 {
				break
			}
			// A line may contain many timestamps for the same text. Bound the
			// expanded text as well as the original response.
			display := clipLyricText(text, remaining)
			remaining -= len(display)
			m, _ := strconv.Atoi(tag[1])
			s, _ := strconv.Atoi(tag[2])
			fraction := 0.0
			if tag[3] != "" {
				n, _ := strconv.Atoi(tag[3])
				denom := 1.0
				for range tag[3] {
					denom *= 10
				}
				fraction = float64(n) / denom
			}
			result = append(result, Line{float64(m*60+s) + fraction, display})
		}
	}
	if len(result) == 0 {
		return plain()
	}
	sort.SliceStable(result, func(i, j int) bool { return result[i].At < result[j].At })
	return result
}
