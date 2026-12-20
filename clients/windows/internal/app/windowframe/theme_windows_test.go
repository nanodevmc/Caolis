//go:build windows

package windowframe

import "testing"

func TestTitleBarPalette(t *testing.T) {
	if got := ColorRef(0x123456); got != 0x563412 {
		t.Fatalf("COLORREF = %#x", got)
	}
	seen := map[Palette]bool{}
	for _, theme := range []string{"dark-lime", "dark-ocean", "dark-violet", "dark-amber"} {
		p := Colors(theme)
		if p.Background == 0 || p.Foreground == 0 || seen[p] {
			t.Fatalf("invalid or duplicate palette for %s: %+v", theme, p)
		}
		seen[p] = true
	}
	if Colors("unknown") != Colors("dark-lime") {
		t.Fatal("unknown themes should use the default palette")
	}
}

func TestCaptionButtons(t *testing.T) {
	const width = 720
	for _, tc := range []struct{ x, want int }{
		{-1, -1}, {0, -1}, {width - 3*ButtonWidth - 1, -1},
		{width - 3*ButtonWidth, 0}, {width - 2*ButtonWidth, 1},
		{width - ButtonWidth, 2}, {width - 1, 2}, {width, -1},
	} {
		if got := Button(width, tc.x); got != tc.want {
			t.Errorf("Button(%d, %d) = %d, want %d", width, tc.x, got, tc.want)
		}
	}
}
