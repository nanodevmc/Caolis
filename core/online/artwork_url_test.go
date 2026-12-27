package online

import "testing"

func TestITunesArtworkURL(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"https://is1-ssl.mzstatic.com/image/thumb/Music/100x100bb.jpg?x=1", "https://is1-ssl.mzstatic.com/image/thumb/Music/600x600bb.jpg?x=1"},
		{"https://example.com/100x100bb.jpg", "https://example.com/100x100bb.jpg"},
		{"http://is1-ssl.mzstatic.com/100x100bb.jpg", "http://is1-ssl.mzstatic.com/100x100bb.jpg"},
		{"https://is1-ssl.mzstatic.com/600x600bb.jpg", "https://is1-ssl.mzstatic.com/600x600bb.jpg"},
	} {
		if got := itunesArtworkURL(tc.in); got != tc.want {
			t.Errorf("itunesArtworkURL(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
