package main

import (
	"bytes"
	"testing"

	"github.com/nanodevmc/caolis/internal/profile"
)

func TestProfileQRImageRoundTrip(t *testing.T) {
	plain, err := (profile.Bundle{ProfileName: "Caolis", PreferredArtists: []string{"Nova"}}).Marshal()
	if err != nil {
		t.Fatal(err)
	}
	qr, err := profile.EncryptQR(plain)
	if err != nil {
		t.Fatal(err)
	}
	var image bytes.Buffer
	if err := writeProfileQR(&image, qr.Payload); err != nil {
		t.Fatal(err)
	}
	payload, err := readProfileQR(&image)
	if err != nil || payload != qr.Payload {
		t.Fatalf("read QR: %v, payload matches: %v", err, payload == qr.Payload)
	}
	if _, err := profile.DecryptQR(payload, "0000000000000000"); err == nil && qr.Code != "0000000000000000" {
		t.Fatal("an incorrect code unlocked the profile")
	}
	if decoded, err := profile.DecryptQR(payload, qr.Code); err != nil || decoded != plain {
		t.Fatalf("decrypt: %v", err)
	}
}

func TestProfileQRRejectsInvalidImages(t *testing.T) {
	if _, err := readProfileQR(bytes.NewBufferString("not an image")); err == nil {
		t.Fatal("accepted invalid image")
	}
	var image bytes.Buffer
	if err := writeProfileQR(&image, "https://example.com"); err != nil {
		t.Fatal(err)
	}
	if _, err := readProfileQR(&image); err == nil {
		t.Fatal("accepted an unrelated QR")
	}
}
