package ui

import (
	"strings"
	"testing"
)

func TestProfileNoticeAllocatesSpaceForLongText(t *testing.T) {
	var s Scene
	notice := strings.Repeat("Long profile transfer error message. ", 8)
	end := addProfilePage(&s, View{Notice: notice}, Rect{W: 300})
	for _, e := range s.Items {
		if e.Text == notice {
			if !e.wrap || e.Box.H <= 26 || end < e.Box.Y+e.Box.H {
				t.Fatalf("notice clipped: %+v, page end %d", e.Box, end)
			}
			return
		}
	}
	t.Fatal("notice missing")
}
