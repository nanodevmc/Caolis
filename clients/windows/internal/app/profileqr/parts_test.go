package profileqr

import (
	"bytes"
	"encoding/base64"
	"strings"
	"testing"

	"github.com/nanodevmc/caolis/internal/profile"
)

func TestCompactTransferRoundTrip(t *testing.T) {
	raw, err := (profile.Bundle{ProfileName: "Слушатель", PreferredArtists: []string{"Artist", "Музыкант"}}).Marshal()
	if err != nil {
		t.Fatal(err)
	}
	q, err := profile.EncryptPortableQR(raw)
	if err != nil {
		t.Fatal(err)
	}
	frames, err := Split(q.Payload)
	if err != nil || len(frames) == 0 {
		t.Fatalf("split: %v", err)
	}
	var c Collector
	var payload string
	for i := len(frames) - 1; i >= 0; i-- {
		var count, total int
		payload, count, total, err = c.Add(frames[i])
		if err != nil || count != len(frames)-i || total != len(frames) {
			t.Fatalf("part %d: %d/%d %v", i, count, total, err)
		}
		if i > 0 {
			_, duplicate, _, err := c.Add(frames[i])
			if err != nil || duplicate != count {
				t.Fatalf("duplicate: %v", err)
			}
		}
	}
	if payload != q.Payload {
		t.Fatal("envelope changed")
	}
	if _, err := profile.DecryptQR(payload, "0000000000000000"); err == nil && q.Code != "0000000000000000" {
		t.Fatal("wrong code accepted")
	}
	decoded, err := profile.DecryptQR(payload, q.Code)
	if err != nil || decoded != raw {
		t.Fatalf("decrypt: %v", err)
	}
}

func TestCompactFramesAreSmallAndReadable(t *testing.T) {
	// A synthetic envelope exercises multiple symbols without a KDF.
	raw := make([]byte, 1500)
	for i := range raw {
		raw[i] = byte(i * 37)
	}
	payload := legacyPrefix + base64.RawURLEncoding.EncodeToString(raw)
	frames, err := Split(payload)
	if err != nil || len(frames) < 2 {
		t.Fatalf("split: %v", err)
	}
	var c Collector
	for _, frame := range frames {
		if len(frame) > partSize+32 {
			t.Fatal("oversized frame")
		}
		var png bytes.Buffer
		if err := Write(&png, frame); err != nil {
			t.Fatal(err)
		}
		got, err := Read(&png)
		if err != nil || got != frame {
			t.Fatalf("image round trip: %v", err)
		}
		if _, _, _, err = c.Add(got); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, _, err := c.Add(strings.TrimSuffix(frames[0], ":")); err == nil {
		t.Fatal("malformed frame accepted")
	}
}

func TestCompactFrameChecksumRejectsCorruption(t *testing.T) {
	payload := legacyPrefix + base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{42}, 400))
	frames, err := Split(payload)
	if err != nil {
		t.Fatal(err)
	}
	frames[0] = frames[0][:len(frames[0])-2] + "1:"
	var c Collector
	var failed bool
	for _, f := range frames {
		if _, _, _, err := c.Add(f); err != nil {
			failed = true
			break
		}
	}
	if !failed {
		t.Fatal("corrupt frame accepted")
	}
}
