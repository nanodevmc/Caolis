package profile

import (
	"bytes"
	"crypto/pbkdf2"
	"crypto/sha256"
	"encoding/base64"
	"testing"
)

func TestLegacyEncryptedQRStillRequiresItsCode(t *testing.T) {
	plain, err := (Bundle{ProfileName: "Legacy"}).Marshal()
	if err != nil {
		t.Fatal(err)
	}
	compressed, err := compress([]byte(plain))
	if err != nil {
		t.Fatal(err)
	}
	// Fixed values are used only to construct a legacy test envelope.
	salt := bytes.Repeat([]byte{1}, 16)
	wrapNonce := bytes.Repeat([]byte{2}, 12)
	dataNonce := bytes.Repeat([]byte{3}, 12)
	dataKey := bytes.Repeat([]byte{4}, 32)
	key, err := pbkdf2.Key(sha256.New, "12345678", salt, kdfIterations, 32)
	if err != nil {
		t.Fatal(err)
	}
	wrapped, err := seal(key, wrapNonce, dataKey)
	if err != nil {
		t.Fatal(err)
	}
	encrypted, err := seal(dataKey, dataNonce, compressed)
	if err != nil {
		t.Fatal(err)
	}
	packed := append(append(append(append(salt, wrapNonce...), dataNonce...), wrapped...), encrypted...)
	payload := legacyEncryptedPrefix + base64.RawURLEncoding.EncodeToString(packed)
	got, err := DecryptQR(payload, "12345678")
	if err != nil || got != plain {
		t.Fatalf("legacy transfer: got %q, error %v", got, err)
	}
	if _, err := DecryptQR(payload, "1234567890123456"); err == nil {
		t.Fatal("legacy QR accepted a v3 code")
	}
	packed[len(packed)-1] ^= 1
	if _, err := DecryptQR(legacyEncryptedPrefix+base64.RawURLEncoding.EncodeToString(packed), "12345678"); err == nil {
		t.Fatal("tampered legacy QR was accepted")
	}
}
