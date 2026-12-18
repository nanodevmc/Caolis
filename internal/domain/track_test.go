package domain

import "testing"

func TestArtistCredits(t *testing.T) {
	track := Track{Artist: "VILLIAN × madk1d, VILLIAN"}
	names := ArtistNames(track)
	if len(names) != 2 || names[0] != "VILLIAN" || names[1] != "madk1d" || !ArtistMatches(track, "MADK1D") {
		t.Fatalf("credits: %v", names)
	}
	if !ArtistMatches(Track{Artist: "AC/DC"}, "AC/DC") || ArtistMatches(track, "Other") {
		t.Fatal("incorrect artist match")
	}
	if !ArtistMatches(Track{Artist: "СМН/CUPSIZE"}, "Cupsize") || ArtistMatches(Track{}, "") {
		t.Fatal("incorrect unspaced credit match")
	}
}
