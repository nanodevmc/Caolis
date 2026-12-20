//go:build windows

package desktop

import (
	"github.com/lxn/walk"
	"github.com/lxn/win"

	"github.com/nanodevmc/caolis/windows/internal/app/windowframe"
)

// The custom caption and canvas are both greedy Walk widgets. Give the caption
// its fixed height and the canvas all remaining space, including after DPI changes.
type fillLayout struct {
	*walk.BoxLayout
	container walk.Container
	caption   win.HWND
}

func (l *fillLayout) Container() walk.Container { return l.container }

func (l *fillLayout) SetContainer(c walk.Container) {
	l.container = c
	if c != nil {
		c.RequestLayout()
	}
}

func (l *fillLayout) CreateLayoutItem(ctx *walk.LayoutContext) walk.ContainerLayoutItem {
	return &fillLayoutItem{ContainerLayoutItem: l.BoxLayout.CreateLayoutItem(ctx), caption: l.caption}
}

type fillLayoutItem struct {
	walk.ContainerLayoutItem
	caption win.HWND
}

func (l *fillLayoutItem) PerformLayout() []walk.LayoutResultItem {
	size := l.Geometry().ClientSize
	dpi := max(96, l.Context().DPI())
	header := 0
	for _, child := range l.Children() {
		if child.Handle() == l.caption && (child.Visible() || child.Geometry().ConsumingSpaceWhenInvisible) {
			header = min(size.Height, walk.IntFrom96DPI(windowframe.Height, dpi))
			break
		}
	}
	var result []walk.LayoutResultItem
	for _, child := range l.Children() {
		if !child.Visible() && !child.Geometry().ConsumingSpaceWhenInvisible {
			continue
		}
		bounds := walk.Rectangle{Y: header, Width: size.Width, Height: max(0, size.Height-header)}
		if child.Handle() == l.caption {
			bounds = walk.Rectangle{Width: size.Width, Height: header}
		}
		result = append(result, walk.LayoutResultItem{Item: child, Bounds: bounds})
	}
	return result
}
