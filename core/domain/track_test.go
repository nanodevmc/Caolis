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
	if names := ArtistNames(Track{Artist: "СМН/madk1d"}); len(names) != 2 || names[0] != "СМН" || names[1] != "madk1d" {
		t.Fatalf("unspaced credits: %v", names)
	}
	if names := ArtistNames(Track{Artist: "AC/DC"}); len(names) != 1 || names[0] != "AC/DC" {
		t.Fatalf("band name: %v", names)
	}
	backing := []string{"untouched", "untouched"}
	ArtistNames(Track{Artist: "СМН/madk1d", Artists: backing[:0]})
	if backing[0] != "untouched" || backing[1] != "untouched" {
		t.Fatalf("modified caller's credits: %v", backing)
	}
}
