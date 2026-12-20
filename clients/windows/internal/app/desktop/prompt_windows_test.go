//go:build windows

package desktop

import (
	ui "github.com/nanodevmc/caolis/windows/internal/app/ui"
)

import (
	"image/png"
	"os"
	"runtime"
	"testing"

	"github.com/lxn/walk"
	"github.com/lxn/win"

	"github.com/nanodevmc/caolis/windows/internal/app/colorscheme"
)

func TestPromptControlsFitAndDoNotOverlap(t *testing.T) {
	for fields := 1; fields <= 4; fields++ {
		bounds := ui.Rect{X: 0, Y: 0, W: promptWidth, H: promptHeight(fields)}
		save, cancel := promptButton(fields, true), promptButton(fields, false)
		for _, box := range []ui.Rect{save, cancel} {
			if box.Intersect(bounds) != box {
				t.Fatalf("%d fields: button outside dialog: %+v", fields, box)
			}
		}
		if save.Intersect(cancel).W != 0 {
			t.Fatalf("%d fields: buttons overlap", fields)
		}
		for i := 0; i < fields; i++ {
			box := promptField(i)
			if box.Intersect(bounds) != box || box.Y+box.H > cancel.Y {
				t.Fatalf("%d fields: field %d overlaps footer", fields, i)
			}
		}
	}
}

func TestPromptUsesThemedNativeFields(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	owner, err := walk.NewMainWindow()
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Dispose()
	owner.SetSuspended(true)
	if err := setFillLayout(owner); err != nil {
		t.Fatal(err)
	}
	r, err := ui.NewRenderer(nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	p, ok := newPromptDialog(owner, r, "dark-ocean", "ru", "Изменить запрос", "Найти текст", []string{"Название", "Исполнитель"}, []string{"Песня", "Автор"})
	if !ok {
		t.Fatal("could not create prompt")
	}
	defer p.dispose()
	if p.p["accent"] != colorscheme.Colors("dark-ocean")["accent"] || len(p.edits) != 2 {
		t.Fatal("prompt did not use the selected theme")
	}
	for i, edit := range p.edits {
		if win.GetParent(edit.Handle()) != p.canvas.Handle() || edit.Text() != []string{"Песня", "Автор"}[i] {
			t.Fatalf("field %d was not initialized", i)
		}
		if win.SendMessage(edit.Handle(), win.WM_GETDLGCODE, 0, 0)&win.DLGC_WANTALLKEYS == 0 {
			t.Fatalf("field %d cannot receive dialog keys", i)
		}
	}
	win.SendMessage(p.edits[0].Handle(), win.WM_KEYDOWN, win.VK_TAB, 0)
	if p.focus != 1 {
		t.Fatalf("Tab did not advance to the next field: %d", p.focus)
	}
	if path := os.Getenv("CAOLIS_PROMPT_PREVIEW"); path != "" {
		bmp, err := walk.NewBitmap(walk.Size{Width: promptWidth, Height: promptHeight(2)})
		if err != nil {
			t.Fatal(err)
		}
		defer bmp.Dispose()
		canvas, err := walk.NewCanvasFromImage(bmp)
		if err != nil {
			t.Fatal(err)
		}
		p.paint(canvas)
		// Native fields are child windows, so draw their text for this preview.
		for i, edit := range p.edits {
			field := promptField(i)
			_ = canvas.DrawText(edit.Text(), r.Font(16, false, false), p.p["text"],
				ui.Wr(ui.Rect{X: field.X + 12, Y: field.Y + 7, W: field.W - 24, H: field.H - 14}),
				walk.TextVCenter|walk.TextSingleLine|walk.TextNoPrefix)
		}
		canvas.Dispose()
		img, err := bmp.ToImage()
		if err != nil {
			t.Fatal(err)
		}
		file, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		if err := png.Encode(file, img); err != nil {
			t.Fatal(err)
		}
	}
	if err := p.edits[1].SetText("Новый автор"); err != nil {
		t.Fatal(err)
	}
	// Close the dialog through its message loop, as the application does.
	p.dialog.Synchronize(p.accept)
	if result := p.dialog.Run(); result != walk.DlgCmdOK {
		t.Fatalf("prompt returned %v", result)
	}
	if len(p.values) != 2 || p.values[0] != "Песня" || p.values[1] != "Новый автор" {
		t.Fatalf("accepted values were lost: %q", p.values)
	}
}
