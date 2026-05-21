package api

import (
	"log"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/podpivasiki/musicbridge/internal/models"
	"github.com/podpivasiki/musicbridge/internal/provider"
	"github.com/podpivasiki/musicbridge/internal/storage"
	"github.com/podpivasiki/musicbridge/internal/transfer"
)

type TransferHandler struct {
	db       *storage.DB
	registry *provider.Registry
	service  *transfer.Service
}

func NewTransferHandler(db *storage.DB, registry *provider.Registry, svc *transfer.Service) *TransferHandler {
	return &TransferHandler{db: db, registry: registry, service: svc}
}

func (h *TransferHandler) Routes() chi.Router {
	r := chi.NewRouter()

	r.Get("/tracks/liked", h.GetLikedTracks)
	r.Get("/playlists", h.GetPlaylists)
	r.Get("/playlists/{id}/tracks", h.GetPlaylistTracks)

	r.Post("/preview", h.Preview)
	r.Post("/execute", h.Execute)

	r.Get("/history", h.GetHistory)
	r.Get("/status/{id}", h.GetTransferStatus)

	return r
}

func (h *TransferHandler) GetLikedTracks(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	source := r.URL.Query().Get("source")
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
		log.Printf("get liked tracks from %s: %v", source, err)
		writeError(w, http.StatusBadGateway, "failed to fetch tracks")
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"provider": source,
		"count":    len(tracks),
		"tracks":   tracks,
	})
}

func (h *TransferHandler) GetPlaylists(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	source := r.URL.Query().Get("source")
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

	playlists, err := userProvider.GetPlaylists(r.Context())
	if err != nil {
		log.Printf("get playlists from %s: %v", source, err)
		writeError(w, http.StatusBadGateway, "failed to fetch playlists")
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"provider":  source,
		"count":     len(playlists),
		"playlists": playlists,
	})
}

func (h *TransferHandler) GetPlaylistTracks(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	source := r.URL.Query().Get("source")
	playlistID := chi.URLParam(r, "id")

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
		log.Printf("get playlist tracks from %s: %v", source, err)
		writeError(w, http.StatusBadGateway, "failed to fetch playlist tracks")
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"provider":    source,
		"playlist_id": playlistID,
		"count":       len(tracks),
		"tracks":      tracks,
	})
}

func (h *TransferHandler) Preview(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req models.TransferRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	result, err := h.service.Preview(r.Context(), userID, req)
	if err != nil {
		log.Printf("preview for user %d: %v", userID, err)
		writeError(w, http.StatusInternalServerError, "preview failed")
		return
	}

	writeJSON(w, http.StatusOK, result)
}

func (h *TransferHandler) Execute(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req models.TransferRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	t, err := h.service.Execute(r.Context(), userID, req)
	if err != nil {
		log.Printf("execute transfer for user %d: %v", userID, err)
		writeError(w, http.StatusInternalServerError, "transfer failed")
		return
	}

	writeJSON(w, http.StatusAccepted, t)
}

func (h *TransferHandler) GetTransferStatus(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid transfer id")
		return
	}

	t, err := h.db.GetTransfer(uint(id))
	if err != nil {
		writeError(w, http.StatusNotFound, "transfer not found")
		return
	}

	if t.UserID != userID {
		writeError(w, http.StatusNotFound, "transfer not found")
		return
	}

	writeJSON(w, http.StatusOK, t)
}

func (h *TransferHandler) GetHistory(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	transfers, err := h.db.GetUserTransfers(userID)
	if err != nil {
		log.Printf("get transfer history: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to fetch history")
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"count":     len(transfers),
		"transfers": transfers,
	})
}
