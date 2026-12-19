package searchquery

import (
	"testing"

	"github.com/nanodevmc/caolis/internal/domain"
)

func TestFieldFilters(t *testing.T) {
	artist := domain.Track{Title: "Blue Moon", Artist: "Villian feat. madk1d"}
	titleOnly := domain.Track{Title: "Villian", Artist: "Other"}
	for _, tc := range []struct {
		input string
		track domain.Track
		want  bool
	}{
		{"author:(Villian)", artist, true},
		{"author:(Villian)", titleOnly, false},
		{"author:madk1d song:(Blue Moon)", artist, true},
		{"author:Villian song:Red", artist, false},
		{"song:(Villian)", titleOnly, true},
		{"song:Villian", artist, false},
		{"автор:(Villian) песня:Blue", artist, true},
		{"author: song:Blue", artist, false},
		{"author:(Villian", artist, true},
	} {
		t.Run(tc.input, func(t *testing.T) {
			if got := Parse(tc.input).MatchesFields(tc.track); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestParseTextAndRemoteQuery(t *testing.T) {
	q := Parse("live author:(The Artist) song:(Blue Moon) remix")
	if q.Author != "The Artist" || q.Song != "Blue Moon" || q.Text != "live remix" || q.RemoteText() != "The Artist Blue Moon live remix" {
		t.Fatalf("unexpected query: %+v", q)
	}
	if Parse("author:").Valid() || Parse("song:()").Valid() {
		t.Fatal("empty filters must be invalid")
	}
}
