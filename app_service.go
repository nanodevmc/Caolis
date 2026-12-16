package main

import (
	"context"
	"errors"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/nanodevmc/caolis/internal/domain"
	"github.com/nanodevmc/caolis/internal/library"
	"github.com/nanodevmc/caolis/internal/listening"
	"github.com/nanodevmc/caolis/internal/lyrics"
	"github.com/nanodevmc/caolis/internal/online"
	"github.com/nanodevmc/caolis/internal/player"
	"github.com/nanodevmc/caolis/internal/preferences"
	"github.com/nanodevmc/caolis/internal/profile"
	"github.com/nanodevmc/caolis/internal/recommend"
	"github.com/wailsapp/wails/v3/pkg/application"
)

type AppService struct {
	app      *application.App
	settings *preferences.Store
	catalog  *library.Catalog
	player   *player.Queue
	history  *listening.Store
	online   *online.Catalog
	artCache string

	mu             sync.RWMutex
	mainWindow     application.Window
	miniWindow     application.Window
	tray           *application.SystemTray
	scanCancels    map[string]context.CancelFunc
	scanTokens     map[string]uint64
	scanSequence   uint64
	onlineTracks   map[string]domain.Track
	onlineArtwork  map[string]string
	onlineOrder    []string
	onlineCancel   context.CancelFunc
	waveActive     bool
	sessionStore   *player.SessionStore
	sessionMu      sync.Mutex
	pendingSession player.Session
}

func NewAppService(settings *preferences.Store, catalog *library.Catalog, queue *player.Queue, history *listening.Store, artworkCache string) *AppService {
	s := &AppService{
		settings: settings, catalog: catalog, player: queue, history: history, online: online.NewCatalog(), artCache: artworkCache,
		scanCancels: make(map[string]context.CancelFunc), scanTokens: make(map[string]uint64), onlineTracks: make(map[string]domain.Track), onlineArtwork: make(map[string]string),
	}
	s.registerOnline(settings.Snapshot().SavedOnlineTracks)
	return s
}

func (s *AppService) attachApp(app *application.App) { s.app = app }

func (s *AppService) attachWindows(mainWindow, miniWindow application.Window) {
	s.mu.Lock()
	s.mainWindow, s.miniWindow = mainWindow, miniWindow
	s.mu.Unlock()
}

func (s *AppService) attachTray(tray *application.SystemTray) {
	s.mu.Lock()
	s.tray = tray
	s.mu.Unlock()
}

func (s *AppService) GetSettings() preferences.Settings { return s.settings.Snapshot() }

func (s *AppService) WriteLog(level, message string) {
	level = strings.ToUpper(strings.TrimSpace(level))
	if level != "ERROR" && level != "WARN" && level != "INFO" && level != "DEBUG" {
		level = "INFO"
	}
	message = strings.ReplaceAll(strings.TrimSpace(message), "\r", " ")
	message = strings.ReplaceAll(message, "\n", " ")
	if len(message) > 2_000 {
		message = message[:2_000]
	}
	log.Printf("frontend [%s] %s", level, message)
}

func (s *AppService) ExportProfileBundle() (string, error) {
	log.Print("profile transfer QR requested")
	settings := s.settings.Snapshot()
	liked := make(map[string]bool, len(settings.LikedTrackIDs))
	for _, id := range settings.LikedTrackIDs {
		liked[id] = true
	}
	preferredArtists := make([]string, 0)
	preferredGenres := make([]string, 0)
	for _, track := range s.allTracks() {
		if liked[track.ID] {
			preferredArtists = append(preferredArtists, track.Artist)
			preferredGenres = append(preferredGenres, track.Genre)
		}
	}
	signals := s.history.Signals(time.Now())
	imported := importedSignals(settings.ImportedProfile)
	mergeCounts(signals.ArtistPlays, imported.ArtistPlays)
	mergeCounts(signals.GenrePlays, imported.GenrePlays)
	mergeCounts(signals.LanguagePlays, imported.LanguagePlays)
	preferredArtists = append(preferredArtists, imported.PreferredArtists...)
	preferredGenres = append(preferredGenres, imported.PreferredGenres...)
	return (profile.Bundle{
		ProfileName:      settings.ProfileName,
		PreferredArtists: preferredArtists,
		PreferredGenres:  preferredGenres,
		ArtistPlays:      signals.ArtistPlays,
		GenrePlays:       signals.GenrePlays,
		LanguagePlays:    signals.LanguagePlays,
		AudioFeatures:    effectiveAudioProfile(settings, imported),
	}).Marshal()
}

func (s *AppService) EncryptProfileBundle(bundle string) (profile.EncryptedQR, error) {
	log.Print("profile transfer bundle encrypted")
	return profile.EncryptQR(bundle)
}

func (s *AppService) GetLyrics(title, artist, album string, duration int) (*lyrics.Record, error) {
	log.Printf("LRCLIB lookup started: title_length=%d artist_length=%d", len([]rune(title)), len([]rune(artist)))
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	result, err := lyrics.NewProvider().Lookup(ctx, lyrics.Query{Title: title, Artist: artist, Album: album, Duration: duration})
	if err != nil {
		log.Printf("LRCLIB lookup failed: %v", err)
		return nil, err
	}
	log.Printf("LRCLIB lookup completed: found=%t", result != nil)
	return result, nil
}

func (s *AppService) UpdateProfileName(name string) error {
	log.Print("local profile name update requested")
	name = strings.TrimSpace(name)
	if len(name) > 48 {
		return errors.New("profile name must be 48 characters or fewer")
	}
	if err := s.settings.Update(func(settings *preferences.Settings) { settings.ProfileName = name }); err != nil {
		return err
	}
	s.publish("settings:updated", s.settings.Snapshot())
	return nil
}

func fullTrack(track domain.Track) bool {
	return !track.Preview && (track.DurationSeconds <= 0 || track.DurationSeconds >= 35)
}

func fullTrackList(tracks []domain.Track) []domain.Track {
	return slices.DeleteFunc(tracks, func(track domain.Track) bool { return !fullTrack(track) })
}

func (s *AppService) GetLibrary() []domain.Track { return fullTrackList(s.catalog.All()) }

func (s *AppService) SearchOnline(query string) ([]domain.Track, error) {
	log.Printf("online search started: query_length=%d", len([]rune(query)))
	s.mu.Lock()
	if s.onlineCancel != nil {
		s.onlineCancel()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	s.onlineCancel = cancel
	s.mu.Unlock()
	defer cancel()

	results, err := s.online.Search(ctx, query)
	if err != nil {
		log.Printf("online search failed: %v", err)
		return nil, err
	}
	log.Printf("online search completed: results=%d", len(results))
	liked := make(map[string]bool)
	for _, id := range s.settings.Snapshot().LikedTrackIDs {
		liked[id] = true
	}
	for i := range results {
		results[i].Liked = liked[results[i].ID]
		stats := s.history.Stats(results[i].ID)
		results[i].PlayCount, results[i].SkipCount = stats.PlayCount, stats.SkipCount
	}
	return s.registerOnline(results), nil
}

func (s *AppService) GetPlayerState() player.State { return s.player.Snapshot() }

func (s *AppService) allTracks() []domain.Track {
	tracks := s.GetLibrary()
	s.mu.RLock()
	for _, track := range s.onlineTracks {
		tracks = append(tracks, track)
	}
	s.mu.RUnlock()
	return fullTrackList(tracks)
}

func (s *AppService) getOnlineTrack(id string) (domain.Track, bool) {
	s.mu.RLock()
	track, ok := s.onlineTracks[id]
	s.mu.RUnlock()
	return track, ok
}

func (s *AppService) getTrack(id string) (domain.Track, bool) {
	if track, ok := s.catalog.Get(id); ok {
		return track, true
	}
	return s.getOnlineTrack(id)
}

func (s *AppService) updateOnlineTrack(track domain.Track) {
	s.mu.Lock()
	s.onlineTracks[track.ID] = track
	s.mu.Unlock()
}

func (s *AppService) onlineQueue(selected domain.Track) []domain.Track {
	s.mu.RLock()
	tracks := make([]domain.Track, 0, len(s.onlineOrder))
	found := false
	for _, id := range s.onlineOrder {
		if track, ok := s.onlineTracks[id]; ok && track.StreamURL != "" {
			tracks = append(tracks, track)
			found = found || id == selected.ID
		}
	}
	s.mu.RUnlock()
	if !found {
		tracks = append(tracks, selected)
	}
	return tracks
}

func (s *AppService) GetRecommendations() []recommend.RankedTrack {
	settings := s.settings.Snapshot()
	likedArtists := make(map[string]bool)
	likedGenres := make(map[string]bool)
	for _, id := range settings.LikedTrackIDs {
		if track, ok := s.getTrack(id); ok {
			likedArtists[strings.ToLower(track.Artist)] = true
			likedGenres[strings.ToLower(track.Genre)] = true
		}
	}
	current := s.player.Snapshot().CurrentID
	history := s.history.Signals(time.Now())
	imported := importedSignals(settings.ImportedProfile)
	mergeCounts(history.ArtistPlays, imported.ArtistPlays)
	mergeCounts(history.GenrePlays, imported.GenrePlays)
	mergeCounts(history.LanguagePlays, imported.LanguagePlays)
	for _, artist := range imported.PreferredArtists {
		likedArtists[strings.ToLower(artist)] = true
	}
	for _, genre := range imported.PreferredGenres {
		likedGenres[strings.ToLower(genre)] = true
	}
	candidates := slices.DeleteFunc(s.allTracks(), func(track domain.Track) bool { return historyTrackDisliked(s.history, track.ID) })
	return recommend.Rank(candidates, (recommend.Signals{
		PreferredArtists:   likedArtists,
		PreferredGenres:    likedGenres,
		ArtistPlayCounts:   history.ArtistPlays,
		GenrePlayCounts:    history.GenrePlays,
		LanguagePlayCounts: history.LanguagePlays,
		TrackPlayCounts:    history.TrackPlays,
		TrackSkipCounts:    history.TrackSkips,
		RecentlyPlayed:     history.RecentTracks,
		CurrentTrack:       current,
		AudioProfile:       effectiveAudioProfile(settings, imported),
	}).WithDislikes(history.Disliked))
}

func historyTrackDisliked(history *listening.Store, id string) bool {
	return history.Stats(id).Disliked
}

func (s *AppService) RestoreLibraries() {
	var scans []<-chan struct{}
	for _, root := range s.settings.Snapshot().MusicFolders {
		scans = append(scans, s.startScan(root))
	}
	go func() {
		for _, scan := range scans {
			<-scan
		}
		s.restorePlaybackSession()
	}()
}

func (s *AppService) SelectMusicFolder(language string) (string, error) {
	if s.app == nil {
		return "", errors.New("application is not ready")
	}
	path, err := s.app.Dialog.OpenFile().
		SetTitle(map[bool]string{true: "\u0412\u044b\u0431\u0435\u0440\u0438\u0442\u0435 \u043f\u0430\u043f\u043a\u0443 \u0441 \u043c\u0443\u0437\u044b\u043a\u043e\u0439", false: "Choose a music folder"}[strings.EqualFold(language, "ru")]).
		CanChooseDirectories(true).
		CanChooseFiles(false).
		PromptForSingleSelection()
	if err != nil || path == "" {
		return "", err
	}
	path, err = filepath.Abs(filepath.Clean(path))
	if err != nil {
		return "", err
	}
	if err := s.settings.Update(func(settings *preferences.Settings) {
		settings.MusicFolders = append(settings.MusicFolders, path)
	}); err != nil {
		return "", err
	}
	s.startScan(path)
	return path, nil
}

func (s *AppService) AddMusicFolder(path string) error {
	log.Print("library folder scan requested")
	path = strings.TrimSpace(path)
	if path == "" {
		return errors.New("folder path is empty")
	}
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return errors.New("music library path is not a directory")
	}
	path, err = filepath.Abs(filepath.Clean(path))
	if err != nil {
		return err
	}
	if err := s.settings.Update(func(settings *preferences.Settings) {
		settings.MusicFolders = append(settings.MusicFolders, path)
	}); err != nil {
		return err
	}
	s.startScan(path)
	return nil
}

func (s *AppService) RemoveMusicFolder(path string) error {
	log.Print("library folder removal requested")
	path = filepath.Clean(strings.TrimSpace(path))
	if path == "." || path == "" {
		return errors.New("folder path is empty")
	}
	if err := s.settings.Update(func(settings *preferences.Settings) {
		folders := settings.MusicFolders[:0]
		for _, folder := range settings.MusicFolders {
			if !strings.EqualFold(filepath.Clean(folder), path) {
				folders = append(folders, folder)
			}
		}
		settings.MusicFolders = folders
	}); err != nil {
		return err
	}
	s.mu.Lock()
	if cancel := s.scanCancels[path]; cancel != nil {
		cancel()
		delete(s.scanCancels, path)
	}
	s.mu.Unlock()
	s.catalog.RemoveRoot(path)
	s.publish("library:updated", s.GetLibrary())
	return nil
}

func (s *AppService) PlayFromLibrary(id string) (domain.Track, error) {
	log.Printf("playback requested: track_id=%s", id)
	tracks := s.GetLibrary()
	selected, ok := s.catalog.Get(id)
	if !ok {
		selected, ok = s.getOnlineTrack(id)
		if ok {
			if selected.StreamURL == "" {
				return domain.Track{}, errors.New("this catalog entry has no playable stream")
			}
			tracks = s.onlineQueue(selected)
		}
	}
	if !ok {
		return domain.Track{}, errors.New("track was not found in the library")
	}
	if !fullTrack(selected) {
		return domain.Track{}, errors.New("track is shorter than 35 seconds or is a preview")
	}
	if len(tracks) == 0 {
		return domain.Track{}, player.ErrEmptyQueue
	}
	s.mu.Lock()
	wasWave := s.waveActive
	s.waveActive = false
	s.mu.Unlock()
	if wasWave {
		s.player.SetOptions(false, s.player.Snapshot().Shuffle)
	}
	if err := s.player.Replace(tracks, id); err != nil {
		return domain.Track{}, err
	}
	track := selected
	_ = s.history.RecordPlay(track, time.Now())
	track.PlayCount = s.history.Stats(track.ID).PlayCount
	if _, ok := s.catalog.Update(id, func(current *domain.Track) { current.PlayCount = track.PlayCount }); !ok {
		s.updateOnlineTrack(track)
	}
	s.publish("player:track", track)
	s.publish("player:state", s.player.Snapshot())
	return track, nil
}

// PlayWave starts a queue in recommendation order and keeps it cycling.
func (s *AppService) PlayWave(trackIDs []string) (domain.Track, error) {
	log.Printf("my-wave playback requested: candidate_tracks=%d", len(trackIDs))
	tracks := make([]domain.Track, 0, len(trackIDs))
	seen := make(map[string]struct{}, len(trackIDs))
	for _, id := range trackIDs {
		if _, ok := seen[id]; ok {
			continue
		}
		track, ok := s.getTrack(id)
		if !ok || !fullTrack(track) || s.history.Stats(id).Disliked {
			continue
		}
		seen[id] = struct{}{}
		tracks = append(tracks, track)
	}
	if len(tracks) == 0 {
		return domain.Track{}, player.ErrEmptyQueue
	}
	if err := s.player.Replace(tracks, tracks[0].ID); err != nil {
		return domain.Track{}, err
	}
	s.mu.Lock()
	s.waveActive = true
	s.mu.Unlock()
	s.player.SetOptions(true, false)
	track := tracks[0]
	_ = s.history.RecordPlay(track, time.Now())
	track.PlayCount = s.history.Stats(track.ID).PlayCount
	if _, ok := s.catalog.Update(track.ID, func(current *domain.Track) { current.PlayCount = track.PlayCount }); !ok {
		s.updateOnlineTrack(track)
	}
	s.publish("player:track", track)
	s.publish("player:state", s.player.Snapshot())
	return track, nil
}

func (s *AppService) TogglePlayback() bool {
	playing := s.player.TogglePlayback()
	log.Printf("playback toggled: playing=%t", playing)
	s.publish("player:state", s.player.Snapshot())
	return playing
}

func (s *AppService) NextTrack() (domain.Track, error) {
	log.Print("next track requested")
	previous := s.player.Snapshot().CurrentID
	if current, ok := s.getTrack(previous); ok && previous != "" {
		_ = s.history.RecordSkip(current)
	}
	track, err := s.player.Next()
	if err == nil {
		if track.ID != previous {
			_ = s.history.RecordPlay(track, time.Now())
		}
		s.publish("player:track", track)
	}
	s.publish("player:state", s.player.Snapshot())
	return track, err
}

func (s *AppService) AutoNextTrack() (domain.Track, error) {
	previous := s.player.Snapshot().CurrentID
	track, err := s.player.Next()
	if err == nil {
		if track.ID != previous {
			_ = s.history.RecordPlay(track, time.Now())
		}
		s.publish("player:track", track)
	}
	s.publish("player:state", s.player.Snapshot())
	return track, err
}

func (s *AppService) PreviousTrack() (domain.Track, error) {
	log.Print("previous track requested")
	previous := s.player.Snapshot().CurrentID
	track, err := s.player.Previous()
	if err == nil {
		if track.ID != previous {
			_ = s.history.RecordPlay(track, time.Now())
		}
		s.publish("player:track", track)
	}
	s.publish("player:state", s.player.Snapshot())
	return track, err
}

func (s *AppService) AddToQueue(id string) error {
	log.Printf("queue add requested: track_id=%s", id)
	track, ok := s.getTrack(id)
	if !ok {
		return errors.New("track was not found in the library")
	}
	if !fullTrack(track) {
		return errors.New("track is shorter than 35 seconds or is a preview")
	}
	s.player.Add(track)
	s.publish("player:state", s.player.Snapshot())
	return nil
}

func (s *AppService) ToggleLike(id string) (bool, error) {
	log.Printf("like toggled: track_id=%s", id)
	track, ok := s.getTrack(id)
	if !ok {
		return false, errors.New("track was not found in the library")
	}
	_, local := s.catalog.Get(id)
	liked := !slices.Contains(s.settings.Snapshot().LikedTrackIDs, id)
	if err := s.settings.Update(func(settings *preferences.Settings) {
		if liked {
			settings.LikedTrackIDs = append(settings.LikedTrackIDs, id)
		} else {
			settings.LikedTrackIDs = slices.DeleteFunc(settings.LikedTrackIDs, func(current string) bool { return current == id })
		}
		if !local {
			settings.SavedOnlineTracks = slices.DeleteFunc(settings.SavedOnlineTracks, func(current domain.Track) bool { return current.ID == id })
			if liked {
				track.Liked = true
				s.mu.RLock()
				track.ArtworkURL = s.onlineArtwork[id]
				s.mu.RUnlock()
				settings.SavedOnlineTracks = append(settings.SavedOnlineTracks, track)
			}
		}
	}); err != nil {
		return false, err
	}
	if liked && s.history.Stats(id).Disliked {
		if err := s.history.SetDisliked(track, false); err != nil {
			log.Printf("clear dislike: %v", err)
		}
		track.Disliked = false
	}
	if local {
		s.catalog.Update(id, func(track *domain.Track) {
			track.Liked = liked
			if liked {
				track.Disliked = false
			}
		})
	} else {
		track.Liked = liked
		s.updateOnlineTrack(track)
	}
	s.publish("library:updated", s.GetLibrary())
	return liked, nil
}

// SetTrackDisliked records explicit feedback used by My Wave.
func (s *AppService) SetTrackDisliked(id string, disliked bool) error {
	track, ok := s.getTrack(id)
	if !ok {
		return errors.New("track was not found in the library")
	}
	if disliked && track.Liked {
		if _, err := s.ToggleLike(id); err != nil {
			return err
		}
		track.Liked = false
	}
	if err := s.history.SetDisliked(track, disliked); err != nil {
		return err
	}
	track.Disliked = disliked
	if _, local := s.catalog.Get(id); local {
		s.catalog.Update(id, func(t *domain.Track) { t.Disliked = disliked })
	} else {
		s.updateOnlineTrack(track)
	}
	if disliked {
		s.mu.RLock()
		wave := s.waveActive
		s.mu.RUnlock()
		if wave {
			next, changed := s.player.Remove(id)
			state := s.player.Snapshot()
			if len(state.Queue) == 0 {
				s.mu.Lock()
				s.waveActive = false
				s.mu.Unlock()
			}
			if changed {
				if next.ID == "" {
					s.publish("player:track", nil)
				} else {
					if state.IsPlaying {
						_ = s.history.RecordPlay(next, time.Now())
					}
					s.publish("player:track", next)
				}
			}
			s.publish("player:state", state)
		}
	}
	s.publish("library:updated", s.GetLibrary())
	return nil
}

func (s *AppService) SetVolume(volume float64) error {
	if err := s.player.SetVolume(volume); err != nil {
		return err
	}
	if err := s.settings.Update(func(settings *preferences.Settings) { settings.Volume = volume }); err != nil {
		return err
	}
	s.publish("player:state", s.player.Snapshot())
	return nil
}

func (s *AppService) SetPlaybackOptions(repeat, shuffle bool) {
	s.player.SetOptions(repeat, shuffle)
	s.publish("player:state", s.player.Snapshot())
}

func (s *AppService) UpdateQuickActions(actions []string) error {
	log.Printf("mini-player actions updated: count=%d", len(actions))
	if err := s.settings.Update(func(settings *preferences.Settings) { settings.QuickActions = slices.Clone(actions) }); err != nil {
		return err
	}
	s.publish("settings:updated", s.settings.Snapshot())
	return nil
}

func (s *AppService) UpdateLanguage(language string) error {
	log.Printf("language preference updated: language=%s", language)
	if err := s.settings.Update(func(settings *preferences.Settings) { settings.Language = strings.ToLower(strings.TrimSpace(language)) }); err != nil {
		return err
	}
	s.publish("settings:updated", s.settings.Snapshot())
	s.updateTrayMenu()
	return nil
}

func (s *AppService) UpdateTheme(theme string) error {
	log.Printf("theme preference updated: theme=%s", theme)
	if err := s.settings.Update(func(settings *preferences.Settings) { settings.Theme = strings.ToLower(strings.TrimSpace(theme)) }); err != nil {
		return err
	}
	s.publish("settings:updated", s.settings.Snapshot())
	return nil
}

func (s *AppService) updateTrayMenu() {
	s.mu.RLock()
	tray := s.tray
	s.mu.RUnlock()
	if tray == nil {
		return
	}
	ru := s.settings.Snapshot().Language == "ru"
	menu := application.NewMenu()
	if ru {
		menu.Add("\u041e\u0442\u043a\u0440\u044b\u0442\u044c Caolis").OnClick(func(*application.Context) { s.ShowMain() })
		menu.Add("\u041c\u0438\u043d\u0438-\u043f\u043b\u0435\u0435\u0440").OnClick(func(*application.Context) { s.ToggleMiniPlayer() })
		menu.Add("\u041d\u0430\u0441\u0442\u0440\u043e\u0439\u043a\u0438").OnClick(func(*application.Context) { s.OpenSettings() })
		menu.AddSeparator()
		menu.Add("\u0412\u044b\u0445\u043e\u0434").OnClick(func(*application.Context) { s.Quit() })
	} else {
		menu.Add("Open Caolis").OnClick(func(*application.Context) { s.ShowMain() })
		menu.Add("Mini-player").OnClick(func(*application.Context) { s.ToggleMiniPlayer() })
		menu.Add("Settings").OnClick(func(*application.Context) { s.OpenSettings() })
		menu.AddSeparator()
		menu.Add("Quit").OnClick(func(*application.Context) { s.Quit() })
	}
	tray.SetTooltip(map[bool]string{true: "Caolis \u2014 \u043c\u0443\u0437\u044b\u043a\u0430\u043b\u044c\u043d\u044b\u0439 \u043f\u043b\u0435\u0435\u0440", false: "Caolis \u2014 Personal music player"}[ru])
	tray.SetMenu(menu)
}

func (s *AppService) UpdateHideToTray(enabled bool) error {
	if err := s.settings.Update(func(settings *preferences.Settings) { settings.HideToTrayOnClose = enabled }); err != nil {
		return err
	}
	s.publish("settings:updated", s.settings.Snapshot())
	return nil
}

func (s *AppService) UpdateTrayRecommendations(enabled bool) error {
	if err := s.settings.Update(func(settings *preferences.Settings) { settings.KeepRecommendations = enabled }); err != nil {
		return err
	}
	s.publish("settings:updated", s.settings.Snapshot())
	return nil
}

func (s *AppService) UpdateAutoplay(enabled bool) error {
	if err := s.settings.Update(func(settings *preferences.Settings) { settings.Autoplay = enabled }); err != nil {
		return err
	}
	s.publish("settings:updated", s.settings.Snapshot())
	return nil
}

func (s *AppService) MediaURL(id string) string { return "/media/" + id }

func (s *AppService) HideToTray() {
	s.mu.RLock()
	window := s.mainWindow
	s.mu.RUnlock()
	if window != nil {
		window.Hide()
	}
}

func (s *AppService) ShowMain() {
	s.mu.RLock()
	mainWindow, miniWindow := s.mainWindow, s.miniWindow
	s.mu.RUnlock()
	if miniWindow != nil {
		miniWindow.Hide()
	}
	if mainWindow != nil {
		mainWindow.Show()
		mainWindow.Focus()
	}
}

func (s *AppService) ToggleMiniPlayer() {
	s.mu.RLock()
	window := s.miniWindow
	s.mu.RUnlock()
	if window == nil {
		return
	}
	if window.IsVisible() {
		window.Hide()
	} else {
		window.Show()
		window.Focus()
	}
}

func (s *AppService) OpenSettings() {
	s.ShowMain()
	s.publish("app:navigate", "settings")
}

func (s *AppService) OpenQueue() {
	s.ShowMain()
	s.publish("app:navigate", "queue")
}

func (s *AppService) HideMiniPlayer() {
	s.mu.RLock()
	window := s.miniWindow
	s.mu.RUnlock()
	if window != nil {
		window.Hide()
	}
}

func (s *AppService) Quit() {
	if s.app != nil {
		s.app.Quit()
	}
}

func (s *AppService) startScan(root string) <-chan struct{} {
	done := make(chan struct{})
	root, err := filepath.Abs(filepath.Clean(root))
	if err != nil {
		s.publish("library:error", err.Error())
		close(done)
		return done
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.mu.Lock()
	if previous := s.scanCancels[root]; previous != nil {
		previous()
	}
	s.scanSequence++
	token := s.scanSequence
	s.scanCancels[root] = cancel
	s.scanTokens[root] = token
	s.mu.Unlock()
	s.publish("library:scan", root)
	go func() {
		defer close(done)
		tracks, err := library.Scan(ctx, root)
		s.mu.Lock()
		if s.scanTokens[root] == token {
			delete(s.scanCancels, root)
			delete(s.scanTokens, root)
		}
		s.mu.Unlock()
		if err != nil {
			if !errors.Is(err, context.Canceled) {
				s.publish("library:error", err.Error())
			}
			return
		}
		settings := s.settings.Snapshot()
		liked := make(map[string]bool)
		for _, id := range settings.LikedTrackIDs {
			liked[id] = true
		}
		for i := range tracks {
			tracks[i].Liked = liked[tracks[i].ID]
			tracks[i].AudioFeatures = settings.TrackFeatures[tracks[i].ID]
			stats := s.history.Stats(tracks[i].ID)
			tracks[i].Disliked = stats.Disliked
			tracks[i].PlayCount = stats.PlayCount
			tracks[i].SkipCount = stats.SkipCount
			s.cacheArtwork(&tracks[i])
		}
		if ctx.Err() != nil {
			return
		}
		s.catalog.Merge(tracks)
		s.publish("library:updated", s.GetLibrary())
	}()
	return done
}

func (s *AppService) cacheArtwork(track *domain.Track) {
	if s.artCache == "" || len(track.Artwork) == 0 {
		return
	}
	extension := map[string]string{
		"image/jpeg": ".jpg",
		"image/png":  ".png",
		"image/webp": ".webp",
		"image/gif":  ".gif",
	}[strings.ToLower(track.ArtworkType)]
	if extension == "" {
		return
	}
	path := filepath.Join(s.artCache, track.ID+extension)
	if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() || info.Size() != int64(len(track.Artwork)) {
		if err := os.MkdirAll(s.artCache, 0o700); err == nil {
			temp := path + ".tmp"
			if err := os.WriteFile(temp, track.Artwork, 0o600); err == nil {
				if err := os.Rename(temp, path); err == nil {
					track.ArtworkPath = path
				}
			}
		}
	} else {
		track.ArtworkPath = path
	}
	track.Artwork = nil
	if track.ArtworkPath != "" {
		track.ArtworkURL = "/art/" + track.ID
	}
}

func (s *AppService) publish(name string, data any) {
	if name == "player:state" {
		s.persistPlaybackSession()
	}
	s.mu.RLock()
	mainWindow, miniWindow := s.mainWindow, s.miniWindow
	s.mu.RUnlock()
	if mainWindow != nil {
		mainWindow.EmitEvent(name, data)
	}
	if miniWindow != nil {
		miniWindow.EmitEvent(name, data)
	}
}
