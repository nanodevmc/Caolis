package core

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"testing"

	"github.com/nanodevmc/caolis/internal/audiofeatures"
	"github.com/nanodevmc/caolis/internal/domain"
)

// Compare the two bridge formats using the same library and feature vectors.
func BenchmarkRankTrackIDsFormats(b *testing.B) {
	const count = 1000
	tracks := make([]domain.Track, count)
	features := make([]float32, audiofeatures.FeatureCount)
	for i := range features {
		features[i] = float32(i) / float32(len(features))
	}
	const recordSize = 4 + audiofeatures.FeatureCount*4
	packed := make([]byte, count*recordSize)
	for i := range tracks {
		tracks[i] = domain.Track{ID: fmt.Sprint(i), Title: fmt.Sprintf("Track %04d", i), Artist: "Artist", AudioFeatures: features}
		record := packed[i*recordSize : (i+1)*recordSize]
		binary.LittleEndian.PutUint32(record, uint32(i))
		for j, value := range features {
			binary.LittleEndian.PutUint32(record[4+j*4:], math.Float32bits(value))
		}
	}
	withJSON, _ := json.Marshal(map[string]any{"tracks": tracks, "signals": map[string]any{"audioProfile": features}})
	for i := range tracks {
		tracks[i].AudioFeatures = nil
	}
	metadata, _ := json.Marshal(map[string]any{"tracks": tracks, "signals": map[string]any{"audioProfile": features}})
	for _, tc := range []struct {
		name string
		json string
		data []byte
	}{
		{"JSON", string(withJSON), nil},
		{"Binary", string(metadata), packed},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				RankTrackIDsWithFeaturesJSON(tc.json, tc.data)
			}
		})
	}
}
