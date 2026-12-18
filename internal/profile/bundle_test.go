package profile

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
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
	if len(qr.Code) != transferCodeDigits || !strings.HasPrefix(qr.Payload, encryptedPrefix) {
		t.Fatalf("invalid encrypted QR envelope: %+v", qr)
	}
	wrong := strings.Repeat("0", transferCodeDigits)
	if wrong == qr.Code {
		wrong = strings.Repeat("1", transferCodeDigits)
	}
	if _, err := DecryptQR(qr.Payload, wrong); err == nil {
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

func TestProfileLimitsCountUnicodeCharacters(t *testing.T) {
	name := strings.Repeat("я", 48)
	if got := LimitName("  " + name + "🎵  "); got != name {
		t.Fatalf("incorrect name limit: %q", got)
	}
	artist := strings.Repeat("я", 100)
	encoded, err := (Bundle{
		ProfileName: name, PreferredArtists: []string{artist},
		ArtistPlays: map[string]int{artist: 1},
	}).Marshal()
	if err != nil {
		t.Fatal(err)
	}
	var result Bundle
	if err := json.Unmarshal([]byte(encoded), &result); err != nil {
		t.Fatal(err)
	}
	if result.ProfileName != name || len(result.PreferredArtists) != 1 || result.ArtistPlays[artist] != 1 {
		t.Fatalf("Unicode values were lost: %+v", result)
	}
	if _, err := (Bundle{ProfileName: name + "я"}).Marshal(); err == nil {
		t.Fatal("expected an overlong Unicode name to be rejected")
	}
}

func TestCountsNormalizeAndCombineWithoutLosingWhitespaceKeys(t *testing.T) {
	got := cleanCounts(map[string]int{" Artist ": 3, "artist": 4, "ARTIST": 2, "other": 1})
	if got["artist"] != 9 || got["other"] != 1 || len(got) != 2 {
		t.Fatalf("incorrect normalized counts: %v", got)
	}
}

func TestOversizedLegacyProfileRejected(t *testing.T) {
	if _, err := decodePlainProfile(plainPrefix + strings.Repeat("A", base64.RawURLEncoding.EncodedLen(maxBundleBytes)+1)); err == nil {
		t.Fatal("oversized legacy profile was accepted")
	}
	if _, err := NormalizeJSON(strings.Repeat(" ", maxBundleBytes+1)); err == nil {
		t.Fatal("oversized JSON was accepted")
	}
}

func TestExportRejectsProfilesThatCannotFitInQR(t *testing.T) {
	random := rand.New(rand.NewPCG(1, 2))
	counts := make(map[string]int, 64)
	for i := 0; i < 64; i++ {
		var name strings.Builder
		for j := 0; j < 80; j++ {
			name.WriteByte(byte('a' + random.IntN(26)))
		}
		counts[fmt.Sprintf("%02d-%s", i, name.String())] = i + 1
	}
	plain, err := (Bundle{ProfileName: "Listener", ArtistPlays: counts}).Marshal()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := EncryptQR(plain); !errors.Is(err, ErrQRTooLarge) {
		t.Fatalf("expected a QR capacity error, got %v", err)
	}
}

func TestRejectsInvalidAudioProfiles(t *testing.T) {
	for _, value := range []float32{-1, 2, float32(math.NaN()), float32(math.Inf(1))} {
		features := make([]float32, 128)
		features[0] = value
		if _, err := (Bundle{AudioFeatures: features}).Marshal(); err == nil {
			t.Fatalf("accepted invalid feature %v", value)
		}
	}
}
