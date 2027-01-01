package recommend

import (
	"testing"

	"github.com/nanodevmc/caolis/core/domain"
)

func TestMergeCandidatesDeduplicatesLocalAndRemote(t *testing.T) {
	local := []domain.Track{
		{ID: "local", Title: "Всё сложно", Artists: []string{"Madk1d", "Cupsize"}},
		{ID: "local-copy", Title: "ВСЕ-сложно", Artists: []string{"Cupsize", "Madk1d"}},
	}
	remote := []domain.Track{
		{ID: "remote", Title: "всё сложно (official audio)", Artist: "Madk1d"},
		{ID: "other", Title: "всё сложно", Artist: "Another artist"},
		{ID: "empty", Title: "", Artist: ""},
	}
	for _, tc := range []struct {
		name       string
		discovered []domain.Track
		want       []string
	}{
		{"local only", nil, []string{"local"}},
		{"mixed", remote, []string{"local", "other", "empty"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := MergeCandidates(local, tc.discovered)
			if len(got) != len(tc.want) {
				t.Fatalf("got %+v, want IDs %v", got, tc.want)
			}
			for i, id := range tc.want {
				if got[i].ID != id {
					t.Errorf("got ID %q, want %q", got[i].ID, id)
				}
			}
		})
	}
}
