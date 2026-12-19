package recommend

import (
	"reflect"
	"testing"

	"github.com/nanodevmc/caolis/internal/domain"
)

func TestArtistSeedsAndMergeCandidates(t *testing.T) {
	local := []domain.Track{{ID: "a", Title: "Song (hitmo.net)", Artist: "Madk1d, Cupsize"}, {ID: "b", Title: "Other", Artist: "Third"}}
	if got := ArtistSeeds(local, nil, 3); !reflect.DeepEqual(got, []string{"Madk1d", "Cupsize", "Third"}) {
		t.Fatalf("missing guest seeds: %v", got)
	}
	merged := MergeCandidates(local, []domain.Track{{ID: "remote", Title: "Song", Artist: "Madk1d"}, {ID: "solo", Title: "Solo", Artist: "Cupsize"}})
	if len(merged) != 3 || merged[0].ID != "a" || merged[2].ID != "solo" {
		t.Fatalf("incorrect merge: %+v", merged)
	}
}
