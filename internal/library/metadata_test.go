package library

import "testing"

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
