//go:build windows

package desktop

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"runtime"
	"syscall"
	"unicode/utf16"
	"unsafe"

	"github.com/lxn/walk"
	"github.com/lxn/win"

	"github.com/nanodevmc/caolis/windows/internal/app/localize"
	"github.com/nanodevmc/caolis/windows/internal/app/profileqr"
)

// Walk's save dialog always sets OFN_FILEMUSTEXIST. Use the Windows save
// dialog directly so a new PNG can be created as well as replaced.
func chooseQRSavePath(owner win.HWND, title, filename string) (string, error) {
	filter := utf16.Encode([]rune("PNG (*.png)\x00*.png\x00\x00"))
	name := make([]uint16, 32768)
	copy(name, syscall.StringToUTF16(filename))
	caption, err := syscall.UTF16PtrFromString(title)
	if err != nil {
		return "", err
	}
	ext, _ := syscall.UTF16PtrFromString("png")
	dlg := win.OPENFILENAME{
		HwndOwner: owner, LpstrFilter: &filter[0], NFilterIndex: 1,
		LpstrFile: &name[0], NMaxFile: uint32(len(name)), LpstrTitle: caption, LpstrDefExt: ext,
		Flags: win.OFN_EXPLORER | win.OFN_OVERWRITEPROMPT | win.OFN_PATHMUSTEXIST | win.OFN_NOCHANGEDIR,
	}
	dlg.LStructSize = uint32(unsafe.Sizeof(dlg))
	ok := win.GetSaveFileName(&dlg)
	runtime.KeepAlive(filter)
	runtime.KeepAlive(name)
	if !ok {
		if code := win.CommDlgExtendedError(); code != 0 {
			return "", fmt.Errorf("save dialog: %d", code)
		}
		return "", nil
	}
	return syscall.UTF16ToString(name), nil
}

func (d *desktop) saveProfileQR() {
	lang := d.m.Settings.SnapshotPreferences().Language
	filename := "Caolis-profile.png"
	if !d.qrLegacy && len(d.qrFrames) > 1 {
		filename = fmt.Sprintf("Caolis-profile-%02d-of-%02d.png", d.qrIndex+1, len(d.qrFrames))
	}
	path, err := chooseQRSavePath(d.main.window.Handle(), localize.Translate("saveQRImage", lang), filename)
	if err != nil {
		d.m.Fail(err)
		return
	}
	if path == "" {
		return
	}
	payload := d.qrPayload
	go func() {
		var data bytes.Buffer
		err := profileqr.Write(&data, payload)
		if err == nil {
			err = os.WriteFile(path, data.Bytes(), 0600)
		}
		select {
		case <-d.stop:
			return
		default:
		}
		d.main.window.Synchronize(func() {
			if d.exiting {
				return
			}
			if err != nil {
				d.m.Fail(err)
			} else {
				d.m.Notice = localize.Translate("qrSaved", lang)
			}
			d.refresh()
		})
	}()
}

func (d *desktop) importProfileImage() {
	lang := d.m.Settings.SnapshotPreferences().Language
	dlg := walk.FileDialog{Title: localize.Translate("importQRImage", lang), Filter: "PNG / JPEG|*.png;*.jpg;*.jpeg|", FilterIndex: 1}
	ok, err := dlg.ShowOpen(d.main.window)
	if err != nil {
		d.m.Fail(err)
		return
	}
	if !ok {
		return
	}
	go func(path string) {
		var payload string
		f, err := os.Open(path)
		if err == nil {
			payload, err = profileqr.Read(f)
			_ = f.Close()
		}
		select {
		case <-d.stop:
			return
		default:
		}
		d.main.window.Synchronize(func() {
			if d.exiting || d.m.Page != "profile" {
				return
			}
			if err != nil {
				log.Printf("read profile QR: %v", err)
				d.m.Notice = localize.Translate("qrImageInvalid", lang)
				d.refresh()
				return
			}
			if profileqr.IsFrame(payload) {
				var received, total int
				payload, received, total, err = d.qrImport.Add(payload)
				if err != nil {
					d.m.Notice = localize.Translate("qrImageInvalid", lang)
					d.refresh()
					return
				}
				if payload == "" {
					d.m.Notice = fmt.Sprintf(localize.Translate("qrProgress", lang), received, total)
					d.refresh()
					return
				}
			}
			v, ok := d.prompt(lang, localize.Translate("importQRImage", lang), localize.Translate("save", lang), []string{localize.Translate("code", lang)}, []string{""})
			if ok {
				d.applyProfileImport(payload, v[0], lang)
			}
		})
	}(dlg.FilePath)
}
