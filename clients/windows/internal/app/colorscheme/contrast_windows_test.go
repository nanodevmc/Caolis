//go:build windows

package colorscheme

import (
	"math"
	"testing"

	"github.com/lxn/walk"
)

func colorLuminance(color walk.Color) float64 {
	channel := func(value byte) float64 {
		v := float64(value) / 255
		if v <= 0.04045 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	return 0.2126*channel(byte(color)) + 0.7152*channel(byte(color>>8)) + 0.0722*channel(byte(color>>16))
}

func themeContrast(a, b walk.Color) float64 {
	first, second := colorLuminance(a), colorLuminance(b)
	return (max(first, second) + 0.05) / (min(first, second) + 0.05)
}

func TestThemeTextContrast(t *testing.T) {
	for _, theme := range []string{"dark-lime", "dark-ocean", "dark-violet", "dark-amber"} {
		palette := Colors(theme)
		for _, foreground := range []string{"text", "muted", "accent"} {
			for _, background := range []string{"bg", "surface", "surface2", "surface3", "hero", "selected"} {
				if ratio := themeContrast(palette[foreground], palette[background]); ratio < 4.5 {
					t.Errorf("%s %s on %s has contrast %.2f", theme, foreground, background, ratio)
				}
			}
		}
		if ratio := themeContrast(palette["onAccent"], palette["accent"]); ratio < 4.5 {
			t.Errorf("%s accent button has contrast %.2f", theme, ratio)
		}
	}
}
