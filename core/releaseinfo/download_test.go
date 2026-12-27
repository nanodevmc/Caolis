package releaseinfo

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"
)

func TestAssetValidation(t *testing.T) {
	hash := fmt.Sprintf("%064x", 1)
	valid := Asset{Name: WindowsInstallerName, URL: ReleasePage + "/download/v1.2.3/" + WindowsInstallerName, Size: 42, SHA256: hash}
	if !valid.Valid("1.2.3") {
		t.Fatal("valid asset rejected")
	}
	for _, change := range []func(*Asset){
		func(a *Asset) { a.URL = "https://evil.example/installer.exe" },
		func(a *Asset) { a.Name = "../Caolis-Setup.exe" },
		func(a *Asset) { a.Size = maxAssetSize + 1 },
		func(a *Asset) { a.SHA256 = "bad" },
	} {
		asset := valid
		change(&asset)
		if asset.Valid("1.2.3") {
			t.Fatalf("accepted invalid asset %+v", asset)
		}
	}
	for _, address := range []string{"http://github.com/x", "https://github.com.evil.example/x", "https://user@github.com/x"} {
		u, _ := url.Parse(address)
		if allowedRedirect(u) {
			t.Fatalf("accepted redirect %s", address)
		}
	}
}

func TestDownloadVerifiesBeforePublishing(t *testing.T) {
	body := []byte("installer bytes")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(body) }))
	defer server.Close()
	digest := sha256.Sum256(body)
	asset := Asset{URL: server.URL, Size: int64(len(body)), SHA256: hex.EncodeToString(digest[:])}
	path := filepath.Join(t.TempDir(), "installer.exe")
	if err := downloadAsset(context.Background(), server.Client(), asset, path); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != string(body) {
		t.Fatalf("download: %q, %v", data, err)
	}
	asset.SHA256 = fmt.Sprintf("%064x", 0)
	bad := filepath.Join(t.TempDir(), "bad.exe")
	if err := downloadAsset(context.Background(), server.Client(), asset, bad); err == nil {
		t.Fatal("accepted wrong digest")
	}
	if _, err := os.Stat(bad); !os.IsNotExist(err) {
		t.Fatal("unverified file was published")
	}
}
