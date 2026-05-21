package spotify

import (
	"bytes"
	"context"
	"encoding/base64"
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
	apiBase   = "https://api.spotify.com/v1"
	authURL   = "https://accounts.spotify.com/authorize"
	tokenURL  = "https://accounts.spotify.com/api/token"
)

var sharedClient = &http.Client{Timeout: 30 * time.Second}

type Provider struct {
	cfg         config.SpotifyConfig
	accessToken string
	userID      string
}

func New(cfg config.SpotifyConfig) *Provider {
	return &Provider{cfg: cfg}
}

func (p *Provider) Name() string { return "spotify" }

func (p *Provider) AuthURL(state string) string {
	scopes := "user-library-read user-library-modify playlist-read-private playlist-modify-public playlist-modify-private"
	params := url.Values{
		"response_type": {"code"},
		"client_id":     {p.cfg.ClientID},
		"redirect_uri":  {p.cfg.RedirectURI},
		"scope":         {scopes},
		"state":         {state},
	}
	return authURL + "?" + params.Encode()
}

func (p *Provider) ExchangeCode(ctx context.Context, code string) (string, string, error) {
	data := url.Values{
		"grant_type":   {"authorization_code"},
		"code":         {code},
		"redirect_uri": {p.cfg.RedirectURI},
	}

	req, err := http.NewRequestWithContext(ctx, "POST", tokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return "", "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString(
		[]byte(p.cfg.ClientID+":"+p.cfg.ClientSecret),
	))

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
		ExpiresIn    int    `json:"expires_in"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", "", fmt.Errorf("decode token: %w", err)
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
	var allTracks []models.TrackDTO
	offset := 0
	limit := 50

	for {
		var resp struct {
			Items []struct {
				Track spTrack `json:"track"`
			} `json:"items"`
			Total int `json:"total"`
			Next  *string `json:"next"`
		}

		params := url.Values{
			"limit":  {strconv.Itoa(limit)},
			"offset": {strconv.Itoa(offset)},
		}

		if err := p.get(ctx, "/me/tracks", params, &resp); err != nil {
			return nil, fmt.Errorf("get liked tracks (offset=%d): %w", offset, err)
		}

		for _, item := range resp.Items {
			allTracks = append(allTracks, item.Track.toDTO())
		}

		if resp.Next == nil || len(resp.Items) < limit {
			break
		}
		offset += limit
	}

	return allTracks, nil
}

func (p *Provider) GetPlaylists(ctx context.Context) ([]models.PlaylistDTO, error) {
	var allPlaylists []models.PlaylistDTO
	offset := 0
	limit := 50

	for {
		var resp struct {
			Items []spPlaylist `json:"items"`
			Next  *string      `json:"next"`
		}

		params := url.Values{
			"limit":  {strconv.Itoa(limit)},
			"offset": {strconv.Itoa(offset)},
		}

		if err := p.get(ctx, "/me/playlists", params, &resp); err != nil {
			return nil, fmt.Errorf("get playlists (offset=%d): %w", offset, err)
		}

		for _, pl := range resp.Items {
			allPlaylists = append(allPlaylists, pl.toDTO())
		}

		if resp.Next == nil || len(resp.Items) < limit {
			break
		}
		offset += limit
	}

	return allPlaylists, nil
}

func (p *Provider) GetPlaylistTracks(ctx context.Context, playlistID string) ([]models.TrackDTO, error) {
	var allTracks []models.TrackDTO
	offset := 0
	limit := 100

	for {
		var resp struct {
			Items []struct {
				Track spTrack `json:"track"`
			} `json:"items"`
			Next *string `json:"next"`
		}

		params := url.Values{
			"limit":  {strconv.Itoa(limit)},
			"offset": {strconv.Itoa(offset)},
		}

		path := fmt.Sprintf("/playlists/%s/tracks", playlistID)
		if err := p.get(ctx, path, params, &resp); err != nil {
			return nil, fmt.Errorf("get playlist tracks (offset=%d): %w", offset, err)
		}

		for _, item := range resp.Items {
			allTracks = append(allTracks, item.Track.toDTO())
		}

		if resp.Next == nil || len(resp.Items) < limit {
			break
		}
		offset += limit
	}

	return allTracks, nil
}

func (p *Provider) SearchTrack(ctx context.Context, artist, title string) ([]models.TrackDTO, error) {
	query := fmt.Sprintf("track:%s artist:%s", title, artist)

	var resp struct {
		Tracks struct {
			Items []spTrack `json:"items"`
		} `json:"tracks"`
	}

	params := url.Values{
		"q":     {query},
		"type":  {"track"},
		"limit": {"5"},
	}

	if err := p.get(ctx, "/search", params, &resp); err != nil {
		return nil, fmt.Errorf("search track: %w", err)
	}

	tracks := make([]models.TrackDTO, 0, len(resp.Tracks.Items))
	for _, t := range resp.Tracks.Items {
		tracks = append(tracks, t.toDTO())
	}

	return tracks, nil
}

func (p *Provider) AddToLiked(ctx context.Context, trackIDs []string) error {
	body := map[string][]string{"ids": trackIDs}
	return p.putJSON(ctx, "/me/tracks", body)
}

func (p *Provider) CreatePlaylist(ctx context.Context, name, description string, trackIDs []string) (string, error) {
	uid, err := p.getUserID(ctx)
	if err != nil {
		return "", err
	}

	body := map[string]interface{}{
		"name":        name,
		"description": description,
		"public":      false,
	}

	var createResp struct {
		ID string `json:"id"`
	}

	path := fmt.Sprintf("/users/%s/playlists", uid)
	if err := p.postJSON(ctx, path, body, &createResp); err != nil {
		return "", fmt.Errorf("create playlist: %w", err)
	}

	for i := 0; i < len(trackIDs); i += 100 {
		end := i + 100
		if end > len(trackIDs) {
			end = len(trackIDs)
		}
		batch := trackIDs[i:end]

		uris := make([]string, len(batch))
		for j, id := range batch {
			uris[j] = "spotify:track:" + id
		}

		addBody := map[string][]string{"uris": uris}
		addPath := fmt.Sprintf("/playlists/%s/tracks", createResp.ID)
		if err := p.postJSON(ctx, addPath, addBody, nil); err != nil {
			return createResp.ID, fmt.Errorf("add tracks to playlist: %w", err)
		}
	}

	return createResp.ID, nil
}

func (p *Provider) getUserID(ctx context.Context) (string, error) {
	if p.userID != "" {
		return p.userID, nil
	}

	var resp struct {
		ID string `json:"id"`
	}
	if err := p.get(ctx, "/me", nil, &resp); err != nil {
		return "", fmt.Errorf("get user profile: %w", err)
	}

	p.userID = resp.ID
	return p.userID, nil
}

func (p *Provider) get(ctx context.Context, path string, params url.Values, result interface{}) error {
	u := apiBase + path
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

func (p *Provider) postJSON(ctx context.Context, path string, body interface{}, result interface{}) error {
	jsonBody, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("marshal body: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", apiBase+path, bytes.NewReader(jsonBody))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	p.setHeaders(req)

	return p.doRequest(req, result)
}

func (p *Provider) putJSON(ctx context.Context, path string, body interface{}) error {
	jsonBody, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("marshal body: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "PUT", apiBase+path, bytes.NewReader(jsonBody))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	p.setHeaders(req)

	return p.doRequest(req, nil)
}

func (p *Provider) setHeaders(req *http.Request) {
	req.Header.Set("Authorization", "Bearer "+p.accessToken)
	req.Header.Set("Accept", "application/json")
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

	if resp.StatusCode == http.StatusTooManyRequests {
		retryAfter := resp.Header.Get("Retry-After")
		return &RateLimitError{RetryAfter: retryAfter}
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("Spotify API error (%d): %s", resp.StatusCode, string(body))
	}

	if result != nil && len(body) > 0 {
		if err := json.Unmarshal(body, result); err != nil {
			return fmt.Errorf("decode response: %w", err)
		}
	}

	return nil
}

type RateLimitError struct {
	RetryAfter string
}

func (e *RateLimitError) Error() string {
	return fmt.Sprintf("rate limited, retry after %s seconds", e.RetryAfter)
}

type spTrack struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	DurationMs int    `json:"duration_ms"`
	Artists    []struct {
		Name string `json:"name"`
	} `json:"artists"`
	Album struct {
		Name   string `json:"name"`
		Images []struct {
			URL string `json:"url"`
		} `json:"images"`
	} `json:"album"`
	ExternalIDs struct {
		ISRC string `json:"isrc"`
	} `json:"external_ids"`
	URI string `json:"uri"`
}

func (t spTrack) toDTO() models.TrackDTO {
	artists := make([]string, len(t.Artists))
	for i, a := range t.Artists {
		artists[i] = a.Name
	}

	imageURL := ""
	if len(t.Album.Images) > 0 {
		imageURL = t.Album.Images[0].URL
	}

	return models.TrackDTO{
		Title:      t.Name,
		Artist:     strings.Join(artists, ", "),
		Album:      t.Album.Name,
		DurationMs: t.DurationMs,
		ISRC:       t.ExternalIDs.ISRC,
		ExternalID: t.ID,
		URI:        t.URI,
		ImageURL:   imageURL,
		Provider:   "spotify",
	}
}

type spPlaylist struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Tracks      struct {
		Total int `json:"total"`
	} `json:"tracks"`
	Images []struct {
		URL string `json:"url"`
	} `json:"images"`
	Owner struct {
		ID string `json:"id"`
	} `json:"owner"`
}

func (pl spPlaylist) toDTO() models.PlaylistDTO {
	imageURL := ""
	if len(pl.Images) > 0 {
		imageURL = pl.Images[0].URL
	}

	return models.PlaylistDTO{
		ExternalID:  pl.ID,
		Provider:    "spotify",
		Name:        pl.Name,
		Description: pl.Description,
		TrackCount:  pl.Tracks.Total,
		ImageURL:    imageURL,
	}
}
