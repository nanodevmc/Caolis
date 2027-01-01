package lyrics

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	caolis "github.com/nanodevmc/caolis"
)

func (p *Provider) getCatalogJSON(ctx context.Context, address string, dst any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", caolis.UserAgent())
	req.Header.Set("Accept", "application/json")
	resp, err := p.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("lyrics catalog returned HTTP %d", resp.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(dst)
}

func catalogQuery(q Query) string {
	return strings.TrimSpace(q.Artist + " " + q.Title)
}

func (p *Provider) lookupNetease(ctx context.Context, q Query) (*Record, error) {
	base := strings.TrimRight(p.neteaseURL, "/")
	values := url.Values{"s": {catalogQuery(q)}, "type": {"1"}, "limit": {"12"}}
	var search struct {
		Result struct {
			Songs []struct {
				ID       int64  `json:"id"`
				Name     string `json:"name"`
				Duration int    `json:"duration"`
				Artists  []struct {
					Name string `json:"name"`
				} `json:"artists"`
			} `json:"songs"`
		} `json:"result"`
	}
	if err := p.getCatalogJSON(ctx, base+"/api/search/get?"+values.Encode(), &search); err != nil {
		return nil, err
	}
	var best Record
	bestID, score := int64(0), 0
	for _, song := range search.Result.Songs {
		var names []string
		for _, artist := range song.Artists {
			names = append(names, artist.Name)
		}
		r := Record{TrackName: song.Name, ArtistName: strings.Join(names, ", "), Duration: float64(song.Duration) / 1000, Source: "NetEase"}
		if s := matchScore(q, r); s >= 80 && s > score && song.ID != 0 {
			best, bestID, score = r, song.ID, s
		}
	}
	if bestID == 0 {
		return nil, nil
	}
	var result struct {
		LRC struct {
			Lyric string `json:"lyric"`
		} `json:"lrc"`
	}
	values = url.Values{"id": {strconv.FormatInt(bestID, 10)}, "lv": {"1"}, "kv": {"1"}, "tv": {"-1"}}
	if err := p.getCatalogJSON(ctx, base+"/api/song/lyric?"+values.Encode(), &result); err != nil {
		return nil, err
	}
	best.SyncedLyrics = strings.TrimSpace(result.LRC.Lyric)
	if !hasLyrics(best) {
		return nil, nil
	}
	return &best, nil
}

func (p *Provider) lookupQQ(ctx context.Context, q Query) (*Record, error) {
	base := strings.TrimRight(p.qqURL, "/")
	values := url.Values{"w": {catalogQuery(q)}, "p": {"1"}, "n": {"12"}, "format": {"json"}}
	var search struct {
		Data struct {
			Song struct {
				List []struct {
					Mid      string `json:"songmid"`
					Name     string `json:"songname"`
					Interval int    `json:"interval"`
					Singers  []struct {
						Name string `json:"name"`
					} `json:"singer"`
				} `json:"list"`
			} `json:"song"`
		} `json:"data"`
	}
	if err := p.getCatalogJSON(ctx, base+"/soso/fcgi-bin/client_search_cp?"+values.Encode(), &search); err != nil {
		return nil, err
	}
	var best Record
	mid, score := "", 0
	for _, song := range search.Data.Song.List {
		var names []string
		for _, artist := range song.Singers {
			names = append(names, artist.Name)
		}
		r := Record{TrackName: song.Name, ArtistName: strings.Join(names, ", "), Duration: float64(song.Interval), Source: "QQ Music"}
		if s := matchScore(q, r); s >= 80 && s > score && song.Mid != "" {
			best, mid, score = r, song.Mid, s
		}
	}
	if mid == "" {
		return nil, nil
	}
	var result struct {
		Lyric string `json:"lyric"`
	}
	values = url.Values{"songmid": {mid}, "format": {"json"}, "nobase64": {"1"}}
	if err := p.getCatalogJSON(ctx, base+"/lyric/fcgi-bin/fcg_query_lyric_new.fcg?"+values.Encode(), &result); err != nil {
		return nil, err
	}
	best.SyncedLyrics = strings.TrimSpace(html.UnescapeString(result.Lyric))
	if !hasLyrics(best) {
		return nil, nil
	}
	return &best, nil
}
