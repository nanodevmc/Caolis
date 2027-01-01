package recommend

import (
	"fmt"
	"testing"

	"github.com/nanodevmc/caolis/core/domain"
)

func TestDiscoverySeedsRotateAndExcludeDisliked(t *testing.T) {
	var tracks []domain.Track
	for i := 0; i < 40; i++ {
		tracks = append(tracks, domain.Track{Artist: fmt.Sprintf("Artist %02d", i)})
	}
	current := domain.Track{Artist: "Current, Guest"}
	ratings := map[string]int{"artist 00": -1}
	first := DiscoverySeeds(current, []string{"Anchor"}, tracks, nil, ratings, "first")
	second := DiscoverySeeds(current, []string{"Anchor"}, tracks, nil, ratings, "second")
	if len(first) != 8 || first[0] != "Current" || first[1] != "Guest" || first[2] != "Anchor" {
		t.Fatalf("missing current credits: %v", first)
	}
	same := true
	for i, name := range first {
		if name == "Artist 00" {
			t.Fatal("disliked artist used for discovery")
		}
		same = same && name == second[i]
	}
	if same {
		t.Fatalf("discovery did not rotate: %v", first)
	}
}
