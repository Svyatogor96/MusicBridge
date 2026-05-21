package provider

import (
	"context"

	"github.com/podpivasiki/musicbridge/internal/models"
)

// Provider describes a music service integration.
// Instances returned by WithToken are per-request and safe for concurrent use
// across different users. The zero-token instance (from the Registry) should
// only be used for AuthURL / ExchangeCode; all data methods require a token.
type Provider interface {
	Name() string
	AuthURL(state string) string
	ExchangeCode(ctx context.Context, code string) (token string, refreshToken string, err error)

	// WithToken returns a NEW Provider instance bound to the given access token.
	// The receiver is never mutated — safe for concurrent multi-user access.
	WithToken(accessToken string) Provider

	GetLikedTracks(ctx context.Context) ([]models.TrackDTO, error)
	GetPlaylists(ctx context.Context) ([]models.PlaylistDTO, error)
	GetPlaylistTracks(ctx context.Context, playlistID string) ([]models.TrackDTO, error)

	SearchTrack(ctx context.Context, artist, title string) ([]models.TrackDTO, error)
	AddToLiked(ctx context.Context, trackIDs []string) error
	CreatePlaylist(ctx context.Context, name, description string, trackIDs []string) (string, error)
}

// Registry holds the template (zero-token) Provider for each service.
// Use Get() to obtain the template, then call WithToken() to create a
// per-user instance.
type Registry struct {
	providers map[string]Provider
}

func NewRegistry() *Registry {
	return &Registry{
		providers: make(map[string]Provider),
	}
}

func (r *Registry) Register(p Provider) {
	r.providers[p.Name()] = p
}

// Get returns the template provider (no token set). Callers MUST call
// WithToken() before invoking any data methods.
func (r *Registry) Get(name string) (Provider, bool) {
	p, ok := r.providers[name]
	return p, ok
}

func (r *Registry) List() []string {
	names := make([]string, 0, len(r.providers))
	for name := range r.providers {
		names = append(names, name)
	}
	return names
}
