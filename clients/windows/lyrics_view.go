package main

import (
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/nanodevmc/caolis/internal/lyrics"
)

type lyricLine struct {
	at   float64
	text string
}

type lyricDisplayLine struct {
	text                 string
	source               int
	offset, chars, total int
}

// The drawer uses the same width for wrapping and painting.
func lyricsDrawerBounds(width, height int) rect {
	w := min(448, max(260, width*34/100))
	// The minimum window width is 720. Keep room for the player at that size.
	w = min(w, max(200, width-460))
	w = min(width, w)
	return rect{width - w, 0, w, height}
}

func activeLyricIndex(lines []lyricLine, position float64) int {
	return sort.Search(len(lines), func(i int) bool { return lines[i].at > position }) - 1
}

func lyricDistanceColor(index, active int) string {
	if active < 0 {
		return "muted"
	}
	distance := max(index-active, active-index)
	switch {
	case distance == 0:
		return "text"
	case distance <= 1:
		return "lyric-near"
	case distance <= 3:
		return "lyric-mid"
	default:
		return "lyric-far"
	}
}

func timedLyricElement(e element, index int, rows []lyricDisplayLine, starts []int, lines []lyricLine, duration float64) element {
	row := rows[index]
	start := lines[row.source].at
	next := sort.Search(len(lines)-row.source-1, func(i int) bool {
		return lines[row.source+1+i].at > start
	})
	end := start + 4
	if row.source+1+next < len(lines) {
		end = lines[row.source+1+next].at
	} else if duration > start {
		end = duration
	}
	e.kind = "lyric-line"
	e.lyricStart, e.lyricEnd = start, end
	e.lyricOffset, e.lyricChars, e.lyricTotal = row.offset, row.chars, row.total
	return e
}

// A negative result means the line is inactive. Counts are in Unicode runes.
func lyricVisualStep(e element, position float64) int {
	if position < e.lyricStart || position >= e.lyricEnd || e.lyricEnd <= e.lyricStart || e.lyricTotal <= 0 {
		return -1
	}
	fraction := (position - e.lyricStart) / (e.lyricEnd - e.lyricStart)
	return min(e.lyricChars, max(0, int(math.Ceil(fraction*float64(e.lyricTotal)))-e.lyricOffset))
}

func lyricPrefix(text string, count int) string {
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

// Reuse wrapped rows across scrolls, playback updates and repaint requests.
type lyricLayoutCache struct {
	id, width, count int
	rows             []lyricDisplayLine
	starts           []int
}

func (c *lyricLayoutCache) prepare(id, width int, lines []lyricLine) {
	if c.rows != nil && c.id == id && c.width == width && c.count == len(lines) {
		return
	}
	c.id, c.width, c.count = id, width, len(lines)
	c.rows, c.starts = wrapLyrics(lines, width, 16)
}

// Approximate Segoe UI advances in thousandths of an em. Leave room for
// font differences so the final single-line GDI draw does not clip words.
func lyricRuneWidth(r rune) int {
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

// Wrap display rows while retaining their original timestamp index.
func wrapLyrics(lines []lyricLine, width, size int) ([]lyricDisplayLine, []int) {
	limit := max(1, (width-12)*1000/max(1, size))
	rows := make([]lyricDisplayLine, 0, len(lines))
	starts := make([]int, len(lines))
	for i, line := range lines {
		starts[i] = len(rows)
		var text strings.Builder
		used := 0
		flush := func() {
			value := text.String()
			rows = append(rows, lyricDisplayLine{text: value, source: i, chars: utf8.RuneCountInString(value)})
			text.Reset()
			used = 0
		}
		for _, word := range strings.Fields(line.text) {
			wordWidth := 0
			for _, r := range word {
				wordWidth += lyricRuneWidth(r)
			}
			if used > 0 && used+380+wordWidth > limit {
				flush()
			}
			if used > 0 {
				text.WriteByte(' ')
				used += 380
			}
			for _, r := range word {
				advance := lyricRuneWidth(r)
				if used > 0 && used+advance > limit && advance > 0 {
					flush()
				}
				text.WriteRune(r)
				used += advance
			}
		}
		if text.Len() > 0 || len(rows) == starts[i] {
			flush()
		}
		total := 0
		for j := starts[i]; j < len(rows); j++ {
			rows[j].offset = total
			total += rows[j].chars
		}
		for j := starts[i]; j < len(rows); j++ {
			rows[j].total = total
		}
	}
	return rows, starts
}

var timeTag = regexp.MustCompile(`\[(\d{1,3}):(\d{2})(?:[.:](\d{1,3}))?\]`)

const (
	maxLyricBytes = 256 << 10
	maxLyricLines = 4096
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

func lyricLines(record *lyrics.Record) []lyricLine {
	if record == nil {
		return nil
	}
	plain := func() []lyricLine {
		text := record.PlainLyrics
		if strings.TrimSpace(text) == "" {
			text = record.SyncedLyrics
		}
		text = clipLyricText(text, maxLyricBytes)
		if strings.TrimSpace(text) == "" {
			return nil
		}
		var result []lyricLine
		for _, line := range strings.SplitN(text, "\n", maxLyricLines+1) {
			if len(result) == maxLyricLines {
				break
			}
			result = append(result, lyricLine{-1, strings.TrimSpace(line)})
		}
		return result
	}
	if strings.TrimSpace(record.SyncedLyrics) == "" {
		return plain()
	}
	var result []lyricLine
	remaining := maxLyricBytes
	for _, line := range strings.SplitN(clipLyricText(record.SyncedLyrics, maxLyricBytes), "\n", maxLyricLines+1) {
		if len(result) >= maxLyricLines || remaining <= 0 {
			break
		}
		tags := timeTag.FindAllStringSubmatch(line, maxLyricLines-len(result))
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
			result = append(result, lyricLine{float64(m*60+s) + fraction, display})
		}
	}
	if len(result) == 0 {
		return plain()
	}
	sort.SliceStable(result, func(i, j int) bool { return result[i].at < result[j].at })
	return result
}
