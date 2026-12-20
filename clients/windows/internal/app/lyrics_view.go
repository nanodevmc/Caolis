package app

import (
	"math"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/nanodevmc/caolis/internal/lyrics"
	"github.com/nanodevmc/caolis/windows/internal/app/lyrictext"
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
				wordWidth += lyrictext.RuneWidth(r)
			}
			if used > 0 && used+380+wordWidth > limit {
				flush()
			}
			if used > 0 {
				text.WriteByte(' ')
				used += 380
			}
			for _, r := range word {
				advance := lyrictext.RuneWidth(r)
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

func lyricLines(record *lyrics.Record) []lyricLine {
	parsed := lyrictext.Parse(record)
	if parsed == nil {
		return nil
	}
	lines := make([]lyricLine, len(parsed))
	for i, line := range parsed {
		lines[i] = lyricLine{line.At, line.Text}
	}
	return lines
}
