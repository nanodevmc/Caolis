package main

import (
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/nanodevmc/caolis/internal/lyrics"
)

type lyricLine struct {
	at   float64
	text string
}

var timeTag = regexp.MustCompile(`\[(\d{1,3}):(\d{2})(?:[.:](\d{1,3}))?\]`)

func lyricLines(record *lyrics.Record) []lyricLine {
	if record == nil {
		return nil
	}
	if strings.TrimSpace(record.SyncedLyrics) == "" {
		var result []lyricLine
		for _, line := range strings.Split(record.PlainLyrics, "\n") {
			result = append(result, lyricLine{-1, strings.TrimSpace(line)})
		}
		return result
	}
	var result []lyricLine
	for _, line := range strings.Split(record.SyncedLyrics, "\n") {
		tags := timeTag.FindAllStringSubmatch(line, -1)
		text := strings.TrimSpace(timeTag.ReplaceAllString(line, ""))
		for _, tag := range tags {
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
			result = append(result, lyricLine{float64(m*60+s) + fraction, text})
		}
	}
	sort.SliceStable(result, func(i, j int) bool { return result[i].at < result[j].at })
	return result
}
