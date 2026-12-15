package profile

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
)

func TestMarshalBoundsAndNormalizesPreferenceBundle(t *testing.T) {
	encoded, err := (Bundle{
		ProfileName:      "  Nova  ",
		PreferredArtists: []string{" Artist ", "artist", ""},
		ArtistPlays:      map[string]int{"Artist": 3, "": 7, "Noise": -2},
	}).Marshal()
	if err != nil {
		t.Fatal(err)
	}
	var got Bundle
	if err := json.Unmarshal([]byte(encoded), &got); err != nil {
		t.Fatal(err)
	}
	if got.Schema != Schema || got.ProfileName != "Nova" || len(got.PreferredArtists) != 1 || got.ArtistPlays["artist"] != 3 {
		t.Fatalf("unexpected normalized profile: %+v", got)
	}
	if strings.Contains(encoded, "Noise") {
		t.Fatalf("negative play counts must be dropped: %s", encoded)
	}
}

func TestEncryptedQRRequiresCodeAndRoundTripsNormalizedBundle(t *testing.T) {
	plain, err := (Bundle{ProfileName: "  Caolis  ", PreferredArtists: []string{"Nova", "nova"}}).Marshal()
	if err != nil {
		t.Fatal(err)
	}
	qr, err := EncryptQR(plain)
	if err != nil {
		t.Fatal(err)
	}
	if len(qr.Code) != 8 || !strings.HasPrefix(qr.Payload, encryptedPrefix) {
		t.Fatalf("invalid encrypted QR envelope: %+v", qr)
	}
	if _, err := DecryptQR(qr.Payload, "00000000"); err == nil {
		t.Fatal("wrong code unexpectedly decrypted QR")
	}
	decoded, err := DecryptQR(qr.Payload, qr.Code)
	if err != nil {
		t.Fatal(err)
	}
	var bundle Bundle
	if err := json.Unmarshal([]byte(decoded), &bundle); err != nil {
		t.Fatal(err)
	}
	if bundle.ProfileName != "Caolis" || len(bundle.PreferredArtists) != 1 || bundle.PreferredArtists[0] != "Nova" {
		t.Fatalf("unexpected decrypted profile: %+v", bundle)
	}
}

func TestEncryptedQRRejectsLegacyPlaintext(t *testing.T) {
	plain, err := (Bundle{ProfileName: "local"}).Marshal()
	if err != nil {
		t.Fatal(err)
	}
	legacy := plainPrefix + base64.RawURLEncoding.EncodeToString([]byte(plain))
	if _, err := DecryptQR(legacy, "12345678"); err == nil {
		t.Fatal("plaintext legacy QR must not be accepted for profile import")
	}
}

func TestMarshalRejectsMalformedAudioFeatureProfile(t *testing.T) {
	_, err := (Bundle{AudioFeatures: make([]float32, 127)}).Marshal()
	if err == nil {
		t.Fatal("expected invalid feature vector to be rejected")
	}
}
