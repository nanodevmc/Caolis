package ui

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/nanodevmc/caolis/windows/internal/app/lyrictext"
)

type lyricDisplayLine struct {
	text                         string
	source, offset, chars, total int
}
type LyricLayoutCache struct {
	Rows             []lyricDisplayLine
	Starts           []int
	id, width, count int
	source           *lyrictext.Line
}

func (c *LyricLayoutCache) Prepare(id, width int, lines []lyrictext.Line) {
	var ptr *lyrictext.Line
	if len(lines) > 0 {
		ptr = &lines[0]
	}
	if c.Rows != nil && c.id == id && c.width == width && c.count == len(lines) && c.source == ptr {
		return
	}
	c.id, c.width, c.count, c.source = id, width, len(lines), ptr
	c.Rows, c.Starts = wrapLyrics(lines, width, 16)
}

func wrapLyrics(lines []lyrictext.Line, width, size int) ([]lyricDisplayLine, []int) {
	budget := max(1, (width-8)*1000/max(1, size))
	rows := make([]lyricDisplayLine, 0, len(lines))
	starts := make([]int, len(lines))
	for i, line := range lines {
		starts[i] = len(rows)
		var lineText strings.Builder
		used := 0
		flush := func() {
			t := lineText.String()
			rows = append(rows, lyricDisplayLine{text: t, source: i, chars: utf8.RuneCountInString(t)})
			lineText.Reset()
			used = 0
		}
		for _, word := range strings.Fields(line.Text) {
			wordWidth := 0
			for _, r := range word {
				wordWidth += lyrictext.RuneWidth(r)
			}
			if used > 0 && used+380+wordWidth > budget {
				flush()
			}
			if used > 0 {
				lineText.WriteByte(' ')
				used += 380
			}
			for _, r := range word {
				advance := lyrictext.RuneWidth(r)
				if used > 0 && used+advance > budget {
					flush()
				}
				lineText.WriteRune(r)
				used += advance
			}
		}
		if lineText.Len() > 0 || len(rows) == starts[i] {
			flush()
		}
		n := 0
		for j := starts[i]; j < len(rows); j++ {
			rows[j].offset = n
			n += rows[j].chars
		}
		for j := starts[i]; j < len(rows); j++ {
			rows[j].total = n
		}
	}
	return rows, starts
}

func LyricsDrawerBounds(w, h int) Rect {
	d := min(460, max(260, w*34/100))
	d = min(d, max(180, w-460))
	return Rect{w - d, 0, d, h}
}
func activeLyricIndex(lines []lyrictext.Line, pos float64) int {
	return sort.Search(len(lines), func(i int) bool { return lines[i].At > pos }) - 1
}
func lyricDistanceFade(distance, visible int) float64 {
	// Keep adjacent lines readable and let distant lines recede quickly.
	scale := max(1.0, min(2.0, float64(visible)/8))
	return .94 * (1 - math.Exp(-float64(max(0, distance))*float64(max(0, distance))/(5*scale*scale)))
}
func timedLyricElement(e Element, index int, rows []lyricDisplayLine, starts []int, lines []lyrictext.Line, duration float64) Element {
	row := rows[index]
	at := lines[row.source].At
	end := at + 4
	for i := row.source + 1; i < len(lines); i++ {
		if lines[i].At > at {
			end = lines[i].At
			break
		}
	}
	if row.source == len(lines)-1 && duration > at {
		end = duration
	}
	e.Kind = "lyric-line"
	e.lyricStart, e.lyricEnd = at, end
	e.lyricOffset, e.lyricChars, e.lyricTotal = row.offset, row.chars, row.total
	return e
}
func LyricVisualStep(e Element, pos float64) int {
	if pos < e.lyricStart || pos >= e.lyricEnd || e.lyricEnd <= e.lyricStart || e.lyricTotal <= 0 {
		return -1
	}
	return min(e.lyricChars, max(0, int(math.Ceil((pos-e.lyricStart)/(e.lyricEnd-e.lyricStart)*float64(e.lyricTotal)))-e.lyricOffset))
}

func lyricsPage(v View, w, h int) Scene {
	base := v
	base.Page = v.OverlayPage
	if base.Page == "" || base.Page == "lyrics" {
		base.Page = "home"
	}
	base.Scroll, base.lyricsOpen = v.OverlayScroll, true
	d := LyricsDrawerBounds(w, h)
	s := BuildScene(base, d.X, h)
	s.Width = w
	s.BaseMaxScroll, s.BasePixelScroll, s.BaseScrollArea = s.MaxScroll, s.PixelScroll, s.ScrollArea
	s.drawerStart, s.DrawerBounds = len(s.Items), d
	s.MaxScroll, s.PixelScroll = 0, false
	s.plate(d, "surface", 0)
	s.plate(Rect{d.X, 0, 1, h}, "surface3", 0)
	s.add(Element{Kind: "target", Box: d, Action: "lyrics-panel"})
	s.text(Rect{d.X + 20, 12, d.W - 72, 36}, tr(v, "lyrics"), "text", 21, true, false)
	s.icon(Rect{d.X + d.W - 48, 12, 36, 36}, "close", "back", false)
	s.text(Rect{d.X + 20, 54, d.W - 40, 26}, v.LyricTitle, "text", 16, true, false)
	s.text(Rect{d.X + 20, 80, d.W - 40, 22}, v.LyricArtist, "muted", 14, false, false)
	s.plate(Rect{d.X + 20, 108, d.W - 40, 1}, "surface3", 0)
	s.ScrollArea = Rect{d.X + 20, 116, d.W - 40, max(1, h-206)}
	rows, starts := v.WrappedLyrics, v.LyricStarts
	if !v.LyricsWrapped {
		rows, starts = wrapLyrics(v.LyricLines, d.W-40, 16)
	}
	s.LyricRows = starts
	visible := max(1, s.ScrollArea.H/34)
	s.MaxScroll = max(0, len(rows)-visible)
	first := min(max(0, v.Scroll), s.MaxScroll)
	if v.LyricLoading || len(rows) == 0 {
		key := "noLyrics"
		if v.LyricLoading {
			key = "loading"
		}
		s.text(Rect{d.X + 20, 120, d.W - 40, 32}, tr(v, key), "muted", 15, false, false)
	} else {
		active := activeLyricIndex(v.LyricLines, v.Position)
		for i := first; i < min(len(rows), first+visible); i++ {
			row := rows[i]
			e := Element{Kind: "text", Box: Rect{d.X + 20, 118 + (i-first)*34, d.W - 40, 32}, Text: row.text, color: "muted", size: 16}
			if v.LyricLines[row.source].At >= 0 {
				if v.LyricFollows {
					e = timedLyricElement(e, i, rows, starts, v.LyricLines, v.Duration)
					if row.source != active && active >= 0 && active < len(starts) {
						e.fade = lyricDistanceFade(max(i-starts[active], starts[active]-i), visible)
					}
					e.color, e.fadeBg = "text", "surface"
				}
				e.Action = fmt.Sprintf("lyric-seek:%d", row.source)
			}
			s.add(e)
		}
	}
	s.plate(Rect{d.X + 20, h - 82, d.W - 40, 1}, "surface3", 0)
	s.text(Rect{d.X + 20, h - 78, d.W - 40, 24}, v.LyricSource, "muted", 12, false, false)
	s.text(Rect{d.X + 20, h - 46, 80, 32}, "Genius", "accent", 13, false, false)
	s.add(Element{Kind: "target", Box: Rect{d.X + 20, h - 46, 80, 32}, Action: "open-genius-lyrics"})
	editWidth := min(126, max(68, d.W-128))
	s.control(Rect{d.X + d.W - 20 - editWidth, h - 46, editWidth, 32}, tr(v, "editShort"), "edit", "edit-lyrics", false)
	return s
}
