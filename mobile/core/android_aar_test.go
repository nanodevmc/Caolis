package core

import (
	"archive/zip"
	"bytes"
	"debug/elf"
	"io"
	"os"
	"testing"
)

// Set CAOLIS_ANDROID_AAR to validate the native libraries in a built AAR.
func TestAndroidAARPageAlignment(t *testing.T) {
	path := os.Getenv("CAOLIS_ANDROID_AAR")
	if path == "" {
		t.Skip("set CAOLIS_ANDROID_AAR to validate an Android AAR")
	}
	z, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	needed := map[string]bool{"jni/arm64-v8a/libgojni.so": false, "jni/x86_64/libgojni.so": false}
	for _, entry := range z.File {
		if _, ok := needed[entry.Name]; !ok {
			continue
		}
		needed[entry.Name] = true
		r, err := entry.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(r)
		_ = r.Close()
		if err != nil {
			t.Fatal(err)
		}
		file, err := elf.NewFile(bytes.NewReader(data))
		if err != nil {
			t.Fatalf("%s: %v", entry.Name, err)
		}
		loads := 0
		for _, segment := range file.Progs {
			if segment.Type != elf.PT_LOAD {
				continue
			}
			loads++
			if segment.Align < 16384 || segment.Off%16384 != segment.Vaddr%16384 {
				t.Errorf("%s: load segment alignment %#x, offset %#x, address %#x", entry.Name, segment.Align, segment.Off, segment.Vaddr)
			}
		}
		if loads == 0 {
			t.Errorf("%s: no loadable segments", entry.Name)
		}
	}
	for name, found := range needed {
		if !found {
			t.Errorf("missing %s", name)
		}
	}
}
