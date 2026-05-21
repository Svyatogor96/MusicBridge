package yandex

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/podpivasiki/musicbridge/internal/config"
	"github.com/podpivasiki/musicbridge/internal/models"
	"github.com/podpivasiki/musicbridge/internal/provider"
)

const (
	baseURL  = "https://api.music.yandex.net"
	oauthURL = "https://oauth.yandex.ru"
)

// sharedClient is reused across all Provider instances (stateless, goroutine-safe).
var sharedClient = &http.Client{Timeout: 30 * time.Second}

type Provider struct {
	cfg         config.YandexConfig
	accessToken string
	uid         int64
}

func New(cfg config.YandexConfig) *Provider {
	return &Provider{cfg: cfg}
}

func (p *Provider) Name() string { return "yandex" }

func (p *Provider) AuthURL(state string) string {
	params := url.Values{
		"response_type": {"code"},
		"client_id":     {p.cfg.ClientID},
		"redirect_uri":  {p.cfg.RedirectURI},
		"state":         {state},
	}
	return oauthURL + "/authorize?" + params.Encode()
}

func (p *Provider) ExchangeCode(ctx context.Context, code string) (string, string, error) {
	data := url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"client_id":     {p.cfg.ClientID},
		"client_secret": {p.cfg.ClientSecret},
	}

	req, err := http.NewRequestWithContext(ctx, "POST", oauthURL+"/token", strings.NewReader(data.Encode()))
	if err != nil {
		return "", "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := sharedClient.Do(req)
	if err != nil {
		return "", "", fmt.Errorf("token request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", "", fmt.Errorf("token exchange failed (%d): %s", resp.StatusCode, body)
	}

	var result struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", "", fmt.Errorf("decode token response: %w", err)
	}

	return result.AccessToken, result.RefreshToken, nil
}

func (p *Provider) WithToken(accessToken string) provider.Provider {
	return &Provider{
		cfg:         p.cfg,
		accessToken: accessToken,
	}
}

func (p *Provider) GetLikedTracks(ctx context.Context) ([]models.TrackDTO, error) {
	uid, err := p.getUserID(ctx)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Result struct {
			Library struct {
				Tracks []struct {
					ID        string `json:"id"`
					Timestamp string `json:"timestamp"`
				} `json:"tracks"`
			} `json:"library"`
		} `json:"result"`
	}

	path := fmt.Sprintf("/users/%d/likes/tracks", uid)
	if err := p.get(ctx, path, nil, &resp); err != nil {
		return nil, fmt.Errorf("get liked tracks: %w", err)
	}

	if len(resp.Result.Library.Tracks) == 0 {
		return []models.TrackDTO{}, nil
	}

	trackIDs := make([]string, len(resp.Result.Library.Tracks))
	for i, t := range resp.Result.Library.Tracks {
		trackIDs[i] = t.ID
	}

	return p.getTracksByIDs(ctx, trackIDs)
}

func (p *Provider) GetPlaylists(ctx context.Context) ([]models.PlaylistDTO, error) {
	uid, err := p.getUserID(ctx)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Result []ymPlaylist `json:"result"`
	}

	path := fmt.Sprintf("/users/%d/playlists/list", uid)
	if err := p.get(ctx, path, nil, &resp); err != nil {
		return nil, fmt.Errorf("get playlists: %w", err)
	}

	playlists := make([]models.PlaylistDTO, 0, len(resp.Result))
	for _, pl := range resp.Result {
		playlists = append(playlists, models.PlaylistDTO{
			ExternalID:  strconv.FormatInt(pl.Kind, 10),
			Provider:    "yandex",
			Name:        pl.Title,
			Description: pl.Description,
			TrackCount:  pl.TrackCount,
			ImageURL:    pl.coverURI(),
		})
	}

	return playlists, nil
}

func (p *Provider) GetPlaylistTracks(ctx context.Context, playlistID string) ([]models.TrackDTO, error) {
	uid, err := p.getUserID(ctx)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Result struct {
			Tracks []struct {
				Track ymTrack `json:"track"`
			} `json:"tracks"`
		} `json:"result"`
	}

	path := fmt.Sprintf("/users/%d/playlists/%s", uid, playlistID)
	if err := p.get(ctx, path, nil, &resp); err != nil {
		return nil, fmt.Errorf("get playlist tracks: %w", err)
	}

	tracks := make([]models.TrackDTO, 0, len(resp.Result.Tracks))
	for _, item := range resp.Result.Tracks {
		tracks = append(tracks, item.Track.toDTO())
	}

	return tracks, nil
}

func (p *Provider) SearchTrack(ctx context.Context, artist, title string) ([]models.TrackDTO, error) {
	query := artist + " " + title

	var resp struct {
		Result struct {
			Tracks struct {
				Results []ymTrack `json:"results"`
			} `json:"tracks"`
		} `json:"result"`
	}

	params := url.Values{
		"text": {query},
		"type": {"track"},
		"page": {"0"},
	}
	if err := p.get(ctx, "/search", params, &resp); err != nil {
		return nil, fmt.Errorf("search track: %w", err)
	}

	tracks := make([]models.TrackDTO, 0, len(resp.Result.Tracks.Results))
	for _, t := range resp.Result.Tracks.Results {
		tracks = append(tracks, t.toDTO())
	}

	return tracks, nil
}

func (p *Provider) AddToLiked(ctx context.Context, trackIDs []string) error {
	uid, err := p.getUserID(ctx)
	if err != nil {
		return err
	}

	data := url.Values{
		"track-ids": {strings.Join(trackIDs, ",")},
	}

	path := fmt.Sprintf("/users/%d/likes/tracks/add-multiple", uid)
	return p.post(ctx, path, data, nil)
}

func (p *Provider) CreatePlaylist(ctx context.Context, name, description string, trackIDs []string) (string, error) {
	uid, err := p.getUserID(ctx)
	if err != nil {
		return "", err
	}

	data := url.Values{
		"title":      {name},
		"visibility": {"public"},
	}

	var createResp struct {
		Result ymPlaylist `json:"result"`
	}

	path := fmt.Sprintf("/users/%d/playlists/create", uid)
	if err := p.post(ctx, path, data, &createResp); err != nil {
		return "", fmt.Errorf("create playlist: %w", err)
	}

	kind := strconv.FormatInt(createResp.Result.Kind, 10)

	if len(trackIDs) > 0 {
		diff := make([]map[string]interface{}, 0, len(trackIDs))
		for i, id := range trackIDs {
			diff = append(diff, map[string]interface{}{
				"op":    "insert",
				"at":    i,
				"tracks": []map[string]string{{"id": id}},
			})
		}
		diffJSON, _ := json.Marshal(diff)

		insertData := url.Values{
			"diff":     {string(diffJSON)},
			"revision": {"1"},
		}

		changePath := fmt.Sprintf("/users/%d/playlists/%s/change", uid, kind)
		if err := p.post(ctx, changePath, insertData, nil); err != nil {
			return kind, fmt.Errorf("add tracks to playlist: %w", err)
		}
	}

	return kind, nil
}

func (p *Provider) getUserID(ctx context.Context) (int64, error) {
	if p.uid != 0 {
		return p.uid, nil
	}

	var resp struct {
		Result struct {
			Account struct {
				UID int64 `json:"uid"`
			} `json:"account"`
		} `json:"result"`
	}

	if err := p.get(ctx, "/account/status", nil, &resp); err != nil {
		return 0, fmt.Errorf("get account status: %w", err)
	}

	p.uid = resp.Result.Account.UID
	return p.uid, nil
}

func (p *Provider) getTracksByIDs(ctx context.Context, ids []string) ([]models.TrackDTO, error) {
	data := url.Values{
		"track-ids": {strings.Join(ids, ",")},
	}

	var resp struct {
		Result []ymTrack `json:"result"`
	}

	if err := p.post(ctx, "/tracks", data, &resp); err != nil {
		return nil, fmt.Errorf("get tracks by ids: %w", err)
	}

	tracks := make([]models.TrackDTO, 0, len(resp.Result))
	for _, t := range resp.Result {
		tracks = append(tracks, t.toDTO())
	}

	return tracks, nil
}

func (p *Provider) get(ctx context.Context, path string, params url.Values, result interface{}) error {
	u := baseURL + path
	if params != nil {
		u += "?" + params.Encode()
	}

	req, err := http.NewRequestWithContext(ctx, "GET", u, nil)
	if err != nil {
		return err
	}
	p.setHeaders(req)

	return p.doRequest(req, result)
}

func (p *Provider) post(ctx context.Context, path string, data url.Values, result interface{}) error {
	req, err := http.NewRequestWithContext(ctx, "POST", baseURL+path, strings.NewReader(data.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	p.setHeaders(req)

	return p.doRequest(req, result)
}

func (p *Provider) setHeaders(req *http.Request) {
	req.Header.Set("Authorization", "OAuth "+p.accessToken)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Yandex-Music-Client", "YandexMusicAndroid/24123456")
}

func (p *Provider) doRequest(req *http.Request, result interface{}) error {
	resp, err := sharedClient.Do(req)
	if err != nil {
		return fmt.Errorf("http request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("API error (%d): %s", resp.StatusCode, string(body))
	}

	if result != nil {
		if err := json.Unmarshal(body, result); err != nil {
			return fmt.Errorf("decode response: %w", err)
		}
	}

	return nil
}

type ymTrack struct {
	ID        interface{} `json:"id"`
	Title     string      `json:"title"`
	DurationMs int        `json:"durationMs"`
	Artists   []struct {
		Name string `json:"name"`
	} `json:"artists"`
	Albums []struct {
		Title string `json:"title"`
	} `json:"albums"`
	CoverURI string `json:"coverUri"`
}

func (t ymTrack) toDTO() models.TrackDTO {
	artist := ""
	if len(t.Artists) > 0 {
		names := make([]string, len(t.Artists))
		for i, a := range t.Artists {
			names[i] = a.Name
		}
		artist = strings.Join(names, ", ")
	}

	album := ""
	if len(t.Albums) > 0 {
		album = t.Albums[0].Title
	}

	externalID := fmt.Sprintf("%v", t.ID)

	imageURL := ""
	if t.CoverURI != "" {
		imageURL = "https://" + strings.Replace(t.CoverURI, "%%", "200x200", 1)
	}

	return models.TrackDTO{
		Title:      t.Title,
		Artist:     artist,
		Album:      album,
		DurationMs: t.DurationMs,
		ExternalID: externalID,
		ImageURL:   imageURL,
		Provider:   "yandex",
	}
}

type ymPlaylist struct {
	Kind        int64  `json:"kind"`
	Title       string `json:"title"`
	Description string `json:"description"`
	TrackCount  int    `json:"trackCount"`
	Cover       struct {
		URI string `json:"uri"`
	} `json:"cover"`
}

func (pl ymPlaylist) coverURI() string {
	if pl.Cover.URI != "" {
		return "https://" + strings.Replace(pl.Cover.URI, "%%", "200x200", 1)
	}
	return ""
}
