package api

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/podpivasiki/musicbridge/internal/export"
	"github.com/podpivasiki/musicbridge/internal/models"
	"github.com/podpivasiki/musicbridge/internal/provider"
	"github.com/podpivasiki/musicbridge/internal/storage"
)

type ExportHandler struct {
	db       *storage.DB
	registry *provider.Registry
	exporter *export.Service
}

func NewExportHandler(db *storage.DB, registry *provider.Registry, exporter *export.Service) *ExportHandler {
	return &ExportHandler{db: db, registry: registry, exporter: exporter}
}

func (h *ExportHandler) Routes() chi.Router {
	r := chi.NewRouter()

	r.Get("/liked", h.ExportLiked)
	r.Get("/playlist/{id}", h.ExportPlaylist)
	r.Get("/formats", h.ListFormats)

	return r
}

func (h *ExportHandler) ListFormats(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"formats": []map[string]string{
			{"id": "json", "name": "JSON", "extension": ".json", "mime": "application/json"},
			{"id": "csv", "name": "CSV", "extension": ".csv", "mime": "text/csv"},
			{"id": "txt", "name": "Plain Text", "extension": ".txt", "mime": "text/plain"},
			{"id": "m3u", "name": "M3U Playlist", "extension": ".m3u", "mime": "audio/x-mpegurl"},
		},
	})
}

func (h *ExportHandler) ExportLiked(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	source := r.URL.Query().Get("source")
	format := r.URL.Query().Get("format")
	if format == "" {
		format = "json"
	}

	p, ok := h.registry.Get(source)
	if !ok {
		writeError(w, http.StatusBadRequest, "unknown source provider")
		return
	}

	token, err := h.db.GetUserToken(userID, source)
	if err != nil {
		writeError(w, http.StatusBadRequest, "not connected to "+source)
		return
	}
	userProvider := p.WithToken(token.AccessToken)

	tracks, err := userProvider.GetLikedTracks(r.Context())
	if err != nil {
		log.Printf("export liked from %s: %v", source, err)
		writeError(w, http.StatusBadGateway, "failed to fetch tracks")
		return
	}

	h.writeExport(w, tracks, format, "liked_tracks")
}

func (h *ExportHandler) ExportPlaylist(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	source := r.URL.Query().Get("source")
	format := r.URL.Query().Get("format")
	playlistID := chi.URLParam(r, "id")
	if format == "" {
		format = "json"
	}

	p, ok := h.registry.Get(source)
	if !ok {
		writeError(w, http.StatusBadRequest, "unknown source provider")
		return
	}

	token, err := h.db.GetUserToken(userID, source)
	if err != nil {
		writeError(w, http.StatusBadRequest, "not connected to "+source)
		return
	}
	userProvider := p.WithToken(token.AccessToken)

	tracks, err := userProvider.GetPlaylistTracks(r.Context(), playlistID)
	if err != nil {
		log.Printf("export playlist from %s: %v", source, err)
		writeError(w, http.StatusBadGateway, "failed to fetch playlist tracks")
		return
	}

	h.writeExport(w, tracks, format, "playlist_"+playlistID)
}

func (h *ExportHandler) writeExport(w http.ResponseWriter, tracks []models.TrackDTO, format, filename string) {
	data, contentType, ext, err := h.exporter.Export(tracks, format)
	if err != nil {
		writeError(w, http.StatusBadRequest, "unsupported export format")
		return
	}

	sanitized := sanitizeFilename(filename)
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", `attachment; filename="`+sanitized+ext+`"`)
	w.WriteHeader(http.StatusOK)
	w.Write(data)
}

func sanitizeFilename(name string) string {
	var result []byte
	for _, c := range []byte(name) {
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' || c == '-' {
			result = append(result, c)
		}
	}
	if len(result) == 0 {
		return "export"
	}
	return string(result)
}
