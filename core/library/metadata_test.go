package library

import (
	"bytes"
	"context"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

func TestDeferredArtworkDoesNotRetainCoversInLibrary(t *testing.T) {
	cover := []byte{0xff, 0xd8, 0xff, 0xd9}
	payload := append([]byte{0}, []byte("image/jpeg\x00\x03\x00")...)
	payload = append(payload, cover...)
	var frame bytes.Buffer
	frame.WriteString("APIC")
	_ = binary.Write(&frame, binary.BigEndian, uint32(len(payload)))
	frame.Write([]byte{0, 0})
	frame.Write(payload)
	n := frame.Len()
	data := append([]byte{'I', 'D', '3', 3, 0, 0, byte(n >> 21 & 127), byte(n >> 14 & 127), byte(n >> 7 & 127), byte(n & 127)}, frame.Bytes()...)
	data = append(data, make([]byte, 16)...)
	root := t.TempDir()
	path := filepath.Join(root, "song.mp3")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	full, err := Scan(context.Background(), root)
	if err != nil || len(full) != 1 || !bytes.Equal(full[0].Artwork, cover) {
		t.Fatalf("normal scan: %+v, %v", full, err)
	}
	deferred, err := ScanWithDeferredArtwork(context.Background(), root)
	if err != nil || len(deferred) != 1 || len(deferred[0].Artwork) != 0 || deferred[0].ArtworkType != "image/jpeg" {
		t.Fatalf("deferred scan: %+v, %v", deferred, err)
	}
	got, mime := ReadEmbeddedArtwork(path)
	if !bytes.Equal(got, cover) || mime != "image/jpeg" {
		t.Fatalf("on-demand artwork: %x %q", got, mime)
	}
}

func TestLanguageFromTrackTagsNormalizesCommonCodes(t *testing.T) {
	cases := []struct{ tag, want string }{
		{"TLAN", "rus"}, {"LANGUAGE", "English"}, {"language", "jpn/eng"},
	}
	for _, test := range cases {
		want := test.want
		if test.tag == "TLAN" {
			want = "Russian"
		} else if test.tag == "language" {
			want = "Japanese"
		}
		if got := languageFromRaw(map[string]interface{}{test.tag: test.want}); got != want {
			t.Errorf("languageFromRaw(%q) = %q, want %q", test.want, got, want)
		}
	}
}

func TestLanguageFromRawSkipsUnknownAndEmptyValues(t *testing.T) {
	if got := languageFromRaw(map[string]interface{}{"TLAN": "", "LANGUAGE": "xxy"}); got != "" {
		t.Fatalf("unknown language was not skipped: %q", got)
	}
}
