//go:build windows

package colorscheme

import "github.com/lxn/walk"

type Palette map[string]walk.Color

func Hex(n uint32) walk.Color { return walk.RGB(byte(n>>16), byte(n>>8), byte(n)) }
func Colors(theme string) Palette {
	accent, on := uint32(0xc9f276), uint32(0x17220b)
	switch theme {
	case "dark-ocean":
		accent = 0x9bd3f5
		on = 0x10232e
	case "dark-violet":
		accent = 0xd0bcff
		on = 0x241742
	case "dark-amber":
		accent = 0xffc779
		on = 0x30200c
	}
	m := map[string]uint32{"bg": 0x11140f, "surface": 0x191d17, "surface2": 0x22271e, "surface3": 0x30372b, "hero": 0x262e20, "selected": 0x303b22, "text": 0xe9eee3, "muted": 0xa5ad9d, "accent": accent, "onAccent": on}
	p := Palette{}
	for k, v := range m {
		p[k] = Hex(v)
	}
	p["lyric-near"] = Mix(p["surface"], p["text"], 0.72)
	p["lyric-mid"] = Mix(p["surface"], p["text"], 0.56)
	p["lyric-far"] = Mix(p["surface"], p["text"], 0.42)
	return p
}

func Mix(background, foreground walk.Color, amount float64) walk.Color {
	channel := func(a, b byte) byte { return byte(float64(a) + (float64(b)-float64(a))*amount + 0.5) }
	return walk.RGB(channel(background.R(), foreground.R()), channel(background.G(), foreground.G()), channel(background.B(), foreground.B()))
}
