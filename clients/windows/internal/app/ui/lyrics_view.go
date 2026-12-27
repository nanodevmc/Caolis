package ui

import ()

import (
	"math"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/nanodevmc/caolis/windows/internal/app/lyrictext"
)

type lyricDisplayLine struct {
	text                 string
	source               int
	offset, chars, total int
}

// The drawer uses the same width for wrapping and painting.
func LyricsDrawerBounds(width, height int) Rect {
	w := min(448, max(260, width*34/100))
	// The minimum window width is 720. Keep room for the player at that size.
	w = min(w, max(200, width-460))
	w = min(width, w)
	return Rect{width - w, 0, w, height}
}

func activeLyricIndex(lines []lyrictext.Line, position float64) int {
	return sort.Search(len(lines), func(i int) bool { return lines[i].At > position }) - 1
}

// Lyric distance fades smoothly across the entire drawer. The floor keeps
// distant lines readable, including when the active line is off screen.
func lyricDistanceFade(distance, visibleRows int) float64 {
	radius := math.Max(3, float64(visibleRows)*0.28)
	return 0.72 * (1 - math.Exp(-float64(max(0, distance))/radius))
}

func timedLyricElement(e Element, index int, rows []lyricDisplayLine, starts []int, lines []lyrictext.Line, duration float64) Element {
	row := rows[index]
	start := lines[row.source].At
	next := sort.Search(len(lines)-row.source-1, func(i int) bool {
		return lines[row.source+1+i].At > start
	})
	end := start + 4
	if row.source+1+next < len(lines) {
		end = lines[row.source+1+next].At
	} else if duration > start {
		end = duration
	}
	e.Kind = "lyric-line"
	e.lyricStart, e.lyricEnd = start, end
	e.lyricOffset, e.lyricChars, e.lyricTotal = row.offset, row.chars, row.total
	return e
}

// A negative result means the line is inactive. Counts are in Unicode runes.
func LyricVisualStep(e Element, position float64) int {
	if position < e.lyricStart || position >= e.lyricEnd || e.lyricEnd <= e.lyricStart || e.lyricTotal <= 0 {
		return -1
	}
	fraction := (position - e.lyricStart) / (e.lyricEnd - e.lyricStart)
	return min(e.lyricChars, max(0, int(math.Ceil(fraction*float64(e.lyricTotal)))-e.lyricOffset))
}

// Reuse wrapped rows across scrolls, playback updates and repaint requests.
type LyricLayoutCache struct {
	id, width, count int
	source           *lyrictext.Line
	Rows             []lyricDisplayLine
	Starts           []int
}

func (c *LyricLayoutCache) Prepare(id, width int, lines []lyrictext.Line) {
	var source *lyrictext.Line
	if len(lines) > 0 {
		source = &lines[0]
	}
	if c.Rows != nil && c.id == id && c.width == width && c.count == len(lines) && c.source == source {
		return
	}
	c.id, c.width, c.count = id, width, len(lines)
	c.source = source
	c.Rows, c.Starts = wrapLyrics(lines, width, 16)
}

// Wrap display rows while retaining their original timestamp index.
func wrapLyrics(lines []lyrictext.Line, width, size int) ([]lyricDisplayLine, []int) {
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
		for _, word := range strings.Fields(line.Text) {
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
