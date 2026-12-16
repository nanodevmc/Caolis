package online

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/nanodevmc/caolis/internal/domain"
)

// Catalog searches independent sources. Entries without StreamURL open their
// source page. Only freely licensed files are offered for in-app playback.
type Catalog struct {
	client  *http.Client
	archive *Provider
	commons string
	deezer  string
	itunes  string
	audius  string
}

func NewCatalog() *Catalog {
	return &Catalog{
		client: &http.Client{Timeout: 10 * time.Second}, archive: NewProvider(),
		commons: "https://commons.wikimedia.org/w/api.php",
		deezer:  "https://api.deezer.com/search/track",
		itunes:  "https://itunes.apple.com/search",
		audius:  "https://api.audius.co/v1",
	}
}

func (c *Catalog) SearchSource(ctx context.Context, query, source string) ([]domain.Track, error) {
	query = strings.TrimSpace(query)
	if len([]rune(query)) > 120 {
		query = string([]rune(query)[:120])
	}
	if len([]rune(query)) < 2 {
		return []domain.Track{}, nil
	}
	switch source {
	case "archive":
		return c.archive.Search(ctx, query)
	case "commons":
		return c.searchCommons(ctx, query)
	case "deezer":
		return c.searchDeezer(ctx, query)
	case "itunes":
		return c.searchITunes(ctx, query)
	case "audius":
		return c.searchAudius(ctx, query)
	default:
		return nil, fmt.Errorf("unknown catalog source %q", source)
	}
}

func (c *Catalog) get(ctx context.Context, endpoint string, target any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "Caolis/0.1 (https://github.com/nanodevmc/Caolis)")
	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("catalog returned HTTP %d", resp.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 12<<20)).Decode(target)
}

func endpointWithQuery(base string, values url.Values) string {
	return base + "?" + values.Encode()
}

type wikiValue struct {
	Value string `json:"value"`
}

// Commons also returns numeric and structured values for unrelated metadata
// fields. Ignore those fields without rejecting the entire search response.
func (v *wikiValue) UnmarshalJSON(data []byte) error {
	var field struct {
		Value json.RawMessage `json:"value"`
	}
	if err := json.Unmarshal(data, &field); err != nil {
		return err
	}
	v.Value = ""
	if len(field.Value) > 0 {
		_ = json.Unmarshal(field.Value, &v.Value)
	}
	return nil
}

type commonsResponse struct {
	Error *struct {
		Info string `json:"info"`
	} `json:"error"`
	Query struct {
		Pages []struct {
			Title     string `json:"title"`
			Index     int    `json:"index"`
			ImageInfo []struct {
				URL            string               `json:"url"`
				DescriptionURL string               `json:"descriptionurl"`
				Mime           string               `json:"mime"`
				ExtMetadata    map[string]wikiValue `json:"extmetadata"`
			} `json:"imageinfo"`
		} `json:"pages"`
	} `json:"query"`
}

var htmlTags = regexp.MustCompile("<[^>]*>")

func cleanWikiText(s string) string {
	return strings.Join(strings.Fields(html.UnescapeString(htmlTags.ReplaceAllString(s, " "))), " ")
}

func openLicense(name string) bool {
	s := strings.ToLower(strings.TrimSpace(name))
	if strings.Contains(s, " nc") || strings.Contains(s, "-nc") || strings.Contains(s, " nd") || strings.Contains(s, "-nd") {
		return false
	}
	return strings.HasPrefix(s, "cc by") || strings.HasPrefix(s, "cc0") || strings.Contains(s, "public domain") || s == "pd"
}

func (c *Catalog) searchCommons(ctx context.Context, query string) ([]domain.Track, error) {
	terms := queryTerms(query)
	words := make([]string, 0, len(terms))
	for _, term := range terms {
		words = append(words, strings.TrimPrefix(strings.TrimSuffix(term, `"`), `text:"`))
	}
	if len(words) == 0 {
		return []domain.Track{}, nil
	}
	values := url.Values{
		"action": {"query"}, "generator": {"search"}, "gsrsearch": {"intitle:" + strings.Join(words, " intitle:") + " filetype:audio"},
		"gsrnamespace": {"6"}, "gsrlimit": {"40"}, "prop": {"imageinfo"},
		"iiprop": {"url|mime|extmetadata"}, "format": {"json"}, "formatversion": {"2"},
	}
	var response commonsResponse
	if err := c.get(ctx, endpointWithQuery(c.commons, values), &response); err != nil {
		return nil, err
	}
	if response.Error != nil {
		return nil, fmt.Errorf("Wikimedia Commons: %s", response.Error.Info)
	}
	sort.SliceStable(response.Query.Pages, func(i, j int) bool { return response.Query.Pages[i].Index < response.Query.Pages[j].Index })
	tracks := make([]domain.Track, 0, len(response.Query.Pages))
	for _, page := range response.Query.Pages {
		if len(page.ImageInfo) == 0 {
			continue
		}
		info := page.ImageInfo[0]
		if !strings.HasPrefix(info.Mime, "audio/") || !strings.HasPrefix(info.URL, "https://") {
			continue
		}
		license := cleanWikiText(info.ExtMetadata["LicenseShortName"].Value)
		if !openLicense(license) {
			continue
		}
		title := cleanWikiText(info.ExtMetadata["ObjectName"].Value)
		if title == "" {
			title = strings.TrimPrefix(page.Title, "File:")
			if dot := strings.LastIndex(title, "."); dot > 0 {
				title = title[:dot]
			}
		}
		artist := cleanWikiText(info.ExtMetadata["Artist"].Value)
		if artist == "" {
			artist = "Wikimedia Commons"
		}
		licenseURL := cleanWikiText(info.ExtMetadata["LicenseUrl"].Value)
		if !strings.HasPrefix(licenseURL, "https://") && !strings.HasPrefix(licenseURL, "http://") {
			licenseURL = info.DescriptionURL
		}
		stream, err := url.Parse(info.URL)
		if err != nil {
			continue
		}
		stream.RawQuery = ""
		tracks = append(tracks, domain.Track{
			ID:    "commons-" + page.Title,
			Title: title, Artist: artist, Source: "Wikimedia Commons · " + license,
			StreamURL: stream.String(), PageURL: info.DescriptionURL, LicenseURL: licenseURL,
		})
	}
	return tracks, nil
}

func (c *Catalog) searchDeezer(ctx context.Context, query string) ([]domain.Track, error) {
	var response struct {
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
		Data []struct {
			ID       int64  `json:"id"`
			Title    string `json:"title"`
			Link     string `json:"link"`
			Duration int    `json:"duration"`
			Artist   struct {
				Name string `json:"name"`
			} `json:"artist"`
			Album struct {
				Title string `json:"title"`
				Cover string `json:"cover_medium"`
			} `json:"album"`
		} `json:"data"`
	}
	if err := c.get(ctx, endpointWithQuery(c.deezer, url.Values{"q": {query}, "limit": {"40"}}), &response); err != nil {
		return nil, err
	}
	if response.Error != nil {
		return nil, fmt.Errorf("Deezer: %s", response.Error.Message)
	}
	tracks := make([]domain.Track, 0, len(response.Data))
	for _, item := range response.Data {
		if item.ID == 0 || !strings.HasPrefix(item.Link, "https://") {
			continue
		}
		tracks = append(tracks, domain.Track{
			ID: "deezer-" + strconv.FormatInt(item.ID, 10), Title: item.Title,
			Artist: item.Artist.Name, Album: item.Album.Title, DurationSeconds: item.Duration,
			ArtworkURL: item.Album.Cover, PageURL: item.Link, Source: "Deezer",
		})
	}
	return tracks, nil
}

func (c *Catalog) searchITunes(ctx context.Context, query string) ([]domain.Track, error) {
	var response struct {
		Results []struct {
			ID       int64  `json:"trackId"`
			Name     string `json:"trackName"`
			Artist   string `json:"artistName"`
			Album    string `json:"collectionName"`
			Duration int    `json:"trackTimeMillis"`
			Artwork  string `json:"artworkUrl100"`
			Link     string `json:"trackViewUrl"`
		} `json:"results"`
	}
	if err := c.get(ctx, endpointWithQuery(c.itunes, url.Values{"term": {query}, "entity": {"song"}, "limit": {"40"}}), &response); err != nil {
		return nil, err
	}
	tracks := make([]domain.Track, 0, len(response.Results))
	for _, item := range response.Results {
		if item.ID == 0 || !strings.HasPrefix(item.Link, "https://") {
			continue
		}
		tracks = append(tracks, domain.Track{
			ID: "itunes-" + strconv.FormatInt(item.ID, 10), Title: item.Name, Artist: item.Artist,
			Album: item.Album, DurationSeconds: item.Duration / 1000, ArtworkURL: item.Artwork,
			PageURL: item.Link, Source: "Apple Music",
		})
	}
	return tracks, nil
}

func (c *Catalog) searchAudius(ctx context.Context, query string) ([]domain.Track, error) {
	var response struct {
		Data []struct {
			ID         string `json:"id"`
			Title      string `json:"title"`
			Genre      string `json:"genre"`
			Duration   int    `json:"duration"`
			Permalink  string `json:"permalink"`
			Streamable bool   `json:"is_streamable"`
			Gated      bool   `json:"is_stream_gated"`
			Deleted    bool   `json:"is_delete"`
			Unlisted   bool   `json:"is_unlisted"`
			Scheduled  bool   `json:"is_scheduled_release"`
			User       struct {
				Name string `json:"name"`
			} `json:"user"`
			Artwork struct {
				Medium string `json:"480x480"`
				Small  string `json:"150x150"`
			} `json:"artwork"`
		} `json:"data"`
	}
	values := url.Values{"query": {query}, "limit": {"40"}, "app_name": {"Caolis"}}
	if err := c.get(ctx, endpointWithQuery(strings.TrimRight(c.audius, "/")+"/tracks/search", values), &response); err != nil {
		return nil, err
	}
	tracks := make([]domain.Track, 0, len(response.Data))
	for _, item := range response.Data {
		if item.ID == "" || !item.Streamable || item.Gated || item.Deleted || item.Unlisted || item.Scheduled {
			continue
		}
		stream := endpointWithQuery(strings.TrimRight(c.audius, "/")+"/tracks/"+url.PathEscape(item.ID)+"/stream", url.Values{"app_name": {"Caolis"}})
		page := "https://audius.co" + item.Permalink
		if !strings.HasPrefix(item.Permalink, "/") || strings.HasPrefix(item.Permalink, "//") {
			page = "https://audius.co/tracks/" + url.PathEscape(item.ID)
		}
		tracks = append(tracks, domain.Track{
			ID: "audius-" + item.ID, Title: item.Title, Artist: item.User.Name, Genre: item.Genre,
			DurationSeconds: item.Duration, Source: "Audius", StreamURL: stream, PageURL: page,
			ArtworkURL: firstNonEmpty(item.Artwork.Medium, item.Artwork.Small),
		})
	}
	return tracks, nil
}
