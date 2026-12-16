package online

import (
	"context"
	"net/url"
	"strings"
)

type ArtistInfo struct {
	Name       string `json:"name"`
	Summary    string `json:"summary"`
	PageURL    string `json:"pageUrl"`
	ArtworkURL string `json:"artworkUrl"`
}

type wikiSummary struct {
	Type        string `json:"type"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Extract     string `json:"extract"`
	Thumbnail   struct {
		Source string `json:"source"`
	} `json:"thumbnail"`
	URLs struct {
		Desktop struct {
			Page string `json:"page"`
		} `json:"desktop"`
	} `json:"content_urls"`
}

// LookupArtist returns a music-related Wikipedia summary when one is available.
func (c *Catalog) LookupArtist(ctx context.Context, name, language string) (*ArtistInfo, error) {
	name = strings.TrimSpace(name)
	if name == "" || len([]rune(name)) > 120 {
		return nil, nil
	}
	languages := []string{"en"}
	if language == "ru" {
		languages = []string{"ru", "en"}
	}
	var lastErr error
	for _, lang := range languages {
		base := "https://" + lang + ".wikipedia.org"
		var summary wikiSummary
		err := c.get(ctx, base+"/api/rest_v1/page/summary/"+url.PathEscape(strings.ReplaceAll(name, " ", "_")), &summary)
		if err == nil && musicSummary(summary, name) {
			return summary.artistInfo(), nil
		}
		if err != nil {
			lastErr = err
		}
		term := name + " musician"
		if lang == "ru" {
			term = name + " музыкант"
		}
		var search struct {
			Query struct {
				Search []struct {
					Title string `json:"title"`
				} `json:"search"`
			} `json:"query"`
		}
		values := url.Values{"action": {"query"}, "list": {"search"}, "srsearch": {term}, "srlimit": {"5"}, "format": {"json"}}
		if err := c.get(ctx, endpointWithQuery(base+"/w/api.php", values), &search); err != nil {
			lastErr = err
			continue
		}
		for _, candidate := range search.Query.Search {
			title := strings.ReplaceAll(candidate.Title, " ", "_")
			summary = wikiSummary{}
			if err := c.get(ctx, base+"/api/rest_v1/page/summary/"+url.PathEscape(title), &summary); err == nil && musicSummary(summary, name) {
				return summary.artistInfo(), nil
			}
		}
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return nil, lastErr
}

func musicSummary(s wikiSummary, name string) bool {
	if s.Type == "disambiguation" || strings.TrimSpace(s.Extract) == "" {
		return false
	}
	title := strings.ToLower(strings.TrimSpace(s.Title))
	name = strings.ToLower(strings.TrimSpace(name))
	if title != name && !strings.HasPrefix(title, name+" (") {
		return false
	}
	desc := strings.ToLower(s.Description + " " + s.Extract)
	for _, word := range []string{"musician", "singer", "rapper", "band", "duo", "composer", "producer", "artist", "dj ", "recording", "музыкант", "пев", "рэпер", "рэп", "групп", "композитор", "исполнител", "продюсер", "диджей", "певиц"} {
		if strings.Contains(desc, word) {
			return true
		}
	}
	return false
}

func (s wikiSummary) artistInfo() *ArtistInfo {
	return &ArtistInfo{Name: s.Title, Summary: s.Extract, PageURL: s.URLs.Desktop.Page, ArtworkURL: s.Thumbnail.Source}
}
