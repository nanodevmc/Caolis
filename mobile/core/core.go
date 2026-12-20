// Package core exposes the shared Caolis business logic to the Android app.
// Keep this API primitive-only so gomobile can generate a small stable AAR.
package core

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"math"
	"time"

	caolis "github.com/nanodevmc/caolis"
	"github.com/nanodevmc/caolis/internal/audiofeatures"
	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/internal/lyrics"
	"github.com/nanodevmc/caolis/internal/maintenance"
	"github.com/nanodevmc/caolis/internal/netcache"
	"github.com/nanodevmc/caolis/internal/online"
	"github.com/nanodevmc/caolis/internal/profile"
	"github.com/nanodevmc/caolis/internal/recommend"
	"github.com/nanodevmc/caolis/internal/releaseinfo"
)

func CurrentVersion() string { return caolis.Version() }

func ProjectURL() string { return caolis.ProjectURL }

func BrowserUserAgent() string { return caolis.BrowserUserAgent() }

// TrackSearchTitle separates source and version annotations from a track title.
func TrackSearchTitle(title string) string { return domain.TrackSearchTitle(title) }

func CurrentChangelog(language string) string {
	return releaseinfo.Notes(caolis.Changelog, caolis.Version(), language)
}

// CheckUpdatesJSON returns an empty string when no newer stable release exists.
func CheckUpdatesJSON() string {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	release, err := releaseinfo.Check(ctx)
	if err != nil {
		return errorJSON(err)
	}
	if release == nil {
		return ""
	}
	return jsonString(release)
}

// DownloadReleaseAsset downloads a verified release file into the app's cache.
// The URL is derived from the validated version and asset name.
func DownloadReleaseAsset(version, name, sha256 string, size int64, path string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	asset := releaseinfo.Asset{
		Name: name, URL: releaseinfo.ReleasePage + "/download/v" + version + "/" + name,
		Size: size, SHA256: sha256,
	}
	if err := releaseinfo.DownloadAsset(ctx, version, asset, path); err != nil {
		return err.Error()
	}
	return ""
}

// ConfigureCache enables the shared public-response cache in an app-owned directory.
func ConfigureCache(directory string) bool { return netcache.Configure(directory) == nil }

// CleanTemporaryFiles removes abandoned cache writes in the app-owned directory.
func CleanTemporaryFiles(directory string) bool {
	_, err := maintenance.CleanPartials(directory, time.Now())
	return err == nil
}

// SearchArchiveJSON searches Internet Archive via the same adapter used by PC.
func SearchArchiveJSON(query string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	tracks, err := online.NewProvider().Search(ctx, query)
	if err != nil {
		return errorJSON(err)
	}
	return jsonString(tracks)
}

func BuildArchiveQuery(text string) string { return online.BuildQuery(text) }

// SearchCatalogSourceJSON lets the UI display each source as it finishes.
func SearchCatalogSourceJSON(query, source string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	return searchCatalogSource(ctx, query, source)
}

func searchCatalogSource(ctx context.Context, query, source string) string {
	tracks, err := online.NewCatalog().SearchSource(ctx, query, source)
	// An interrupted artist page may still leave useful earlier results.
	if err != nil && len(tracks) == 0 {
		return errorJSON(err)
	}
	return jsonString(tracks)
}

// ResolveZaycevStream obtains the current playback URL for a public track.
func ResolveZaycevStream(id string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	address, err := online.NewCatalog().ResolveZaycevStream(ctx, id)
	if err != nil {
		return ""
	}
	return address
}

func ArtistInfoJSON(name, language string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	info, err := online.NewCatalog().LookupArtist(ctx, name, language)
	if err != nil {
		return errorJSON(err)
	}
	return jsonString(info)
}

func LyricsJSON(title, artist, album string, duration int) string {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	record, err := lyrics.NewProvider().Lookup(ctx, lyrics.Query{Title: title, Artist: artist, Album: album, Duration: duration})
	if err != nil {
		return errorJSON(err)
	}
	return jsonString(record)
}

// LookupArtwork resolves missing cover art using the shared metadata search.
func LookupArtwork(title, artist, album string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return online.NewCatalog().LookupArtwork(ctx, title, artist, album)
}

type rankingInput struct {
	Tracks         []domain.Track `json:"tracks"`
	DislikedTracks []domain.Track `json:"dislikedTracks"`
	Signals        struct {
		EarlyTrackSkips  map[string]float64 `json:"earlyTrackSkips"`
		EarlyGenreSkips  map[string]float64 `json:"earlyGenreSkips"`
		EarlyArtistSkips map[string]float64 `json:"earlyArtistSkips"`
		ArtistRatings    map[string]int     `json:"artistRatings"`
		PreferredArtists []string           `json:"preferredArtists"`
		PreferredGenres  []string           `json:"preferredGenres"`
		ArtistPlayCounts map[string]int     `json:"artistPlayCounts"`
		GenrePlayCounts  map[string]int     `json:"genrePlayCounts"`
		LanguageCounts   map[string]int     `json:"languagePlayCounts"`
		TrackPlayCounts  map[string]int     `json:"trackPlayCounts"`
		TrackSkipCounts  map[string]int     `json:"trackSkipCounts"`
		RecentlyPlayed   []string           `json:"recentlyPlayed"`
		CurrentTrack     string             `json:"currentTrack"`
		CurrentArtists   []string           `json:"currentArtists"`
		AudioProfile     []float32          `json:"audioProfile"`
	} `json:"signals"`
}

func rankTracks(inputJSON string, features []byte) ([]recommend.RankedTrack, error) {
	var input rankingInput
	if err := json.Unmarshal([]byte(inputJSON), &input); err != nil {
		return nil, err
	}
	// Sparse records contain a little-endian track index followed by the
	// shared feature vector. This avoids encoding floats as JSON on Android.
	const recordSize = 4 + audiofeatures.FeatureCount*4
	if len(features)%recordSize != 0 {
		return nil, errors.New("invalid audio feature data length")
	}
	for offset := 0; offset < len(features); offset += recordSize {
		index := uint64(binary.LittleEndian.Uint32(features[offset:]))
		if index >= uint64(len(input.Tracks)) || len(input.Tracks[index].AudioFeatures) != 0 {
			return nil, errors.New("invalid or duplicate audio feature index")
		}
		values := make([]float32, audiofeatures.FeatureCount)
		for i := range values {
			value := math.Float32frombits(binary.LittleEndian.Uint32(features[offset+4+i*4:]))
			if math.IsNaN(float64(value)) || math.IsInf(float64(value), 0) || value < 0 || value > 1 {
				return nil, errors.New("invalid audio feature value")
			}
			values[i] = value
		}
		input.Tracks[index].AudioFeatures = values
	}
	signals := (recommend.Signals{
		EarlyTrackSkips:    input.Signals.EarlyTrackSkips,
		EarlyGenreSkips:    input.Signals.EarlyGenreSkips,
		EarlyArtistSkips:   input.Signals.EarlyArtistSkips,
		ArtistRatings:      input.Signals.ArtistRatings,
		PreferredArtists:   stringSet(input.Signals.PreferredArtists),
		PreferredGenres:    stringSet(input.Signals.PreferredGenres),
		ArtistPlayCounts:   input.Signals.ArtistPlayCounts,
		GenrePlayCounts:    input.Signals.GenrePlayCounts,
		LanguagePlayCounts: input.Signals.LanguageCounts,
		TrackPlayCounts:    input.Signals.TrackPlayCounts,
		TrackSkipCounts:    input.Signals.TrackSkipCounts,
		RecentlyPlayed:     stringSet(input.Signals.RecentlyPlayed),
		CurrentTrack:       input.Signals.CurrentTrack,
		CurrentArtists:     input.Signals.CurrentArtists,
		AudioProfile:       input.Signals.AudioProfile,
	}).WithDislikes(input.DislikedTracks)
	return recommend.Rank(input.Tracks, signals), nil
}

// RankTracksJSON returns ranked tracks for existing callers.
func RankTracksJSON(inputJSON string) string {
	ranked, err := rankTracks(inputJSON, nil)
	if err != nil {
		return errorJSON(err)
	}
	tracks := make([]domain.Track, len(ranked))
	for i := range ranked {
		tracks[i] = ranked[i].Track
	}
	return jsonString(tracks)
}

// RankTrackIDsJSON avoids copying full track metadata and feature vectors back
// across the Android bridge when the UI only needs the ordering.
func RankTrackIDsJSON(inputJSON string) string {
	return RankTrackIDsWithFeaturesJSON(inputJSON, nil)
}

// RankTrackIDsWithFeaturesJSON accepts sparse binary feature records from Android.
func RankTrackIDsWithFeaturesJSON(inputJSON string, features []byte) string {
	ranked, err := rankTracks(inputJSON, features)
	if err != nil {
		return errorJSON(err)
	}
	ids := make([]string, len(ranked))
	for i, track := range ranked {
		ids[i] = track.Track.ID
	}
	return jsonString(ids)
}

// AnalyzePCM takes little-endian float32 mono samples and returns 128
// little-endian float32 log-frequency features.
func AnalyzePCM(pcm []byte, sampleRate int) []byte {
	if len(pcm)%4 != 0 {
		return nil
	}
	samples := make([]float32, len(pcm)/4)
	for i := range samples {
		samples[i] = math.Float32frombits(binary.LittleEndian.Uint32(pcm[i*4 : i*4+4]))
	}
	features := audiofeatures.Extract(samples, sampleRate)
	if len(features) != audiofeatures.FeatureCount {
		return nil
	}
	result := make([]byte, len(features)*4)
	for i, value := range features {
		binary.LittleEndian.PutUint32(result[i*4:], math.Float32bits(value))
	}
	return result
}

// EncryptProfileJSON normalizes and encrypts the profile using the common
// AES-GCM/PBKDF2 QR format. The result is JSON with payload and one-time code.
func EncryptProfileJSON(profileJSON string) string {
	qr, err := profile.EncryptQR(profileJSON)
	if err != nil {
		return errorJSON(err)
	}
	return jsonString(qr)
}

func NormalizeProfileJSON(profileJSON string) string {
	normalized, err := profile.NormalizeJSON(profileJSON)
	if err != nil {
		return errorJSON(err)
	}
	return normalized
}

// DecryptProfileQR validates the one-time code and returns normalized profile
// JSON. Plaintext v1 QR data is intentionally rejected.
func DecryptProfileQR(payload, code string) string {
	plain, err := profile.DecryptQR(payload, code)
	if err != nil {
		return errorJSON(err)
	}
	return plain
}

func stringSet(values []string) map[string]bool {
	result := make(map[string]bool, len(values))
	for _, value := range values {
		result[value] = true
	}
	return result
}

func jsonString(value any) string {
	encoded, err := json.Marshal(value)
	if err != nil {
		return errorJSON(err)
	}
	return string(encoded)
}

func errorJSON(err error) string {
	if err == nil {
		err = errors.New("unknown core error")
	}
	encoded, _ := json.Marshal(struct {
		Error string `json:"error"`
	}{Error: err.Error()})
	return string(encoded)
}
