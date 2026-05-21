package api

import (
	"crypto/rand"
	"encoding/hex"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/golang-jwt/jwt/v5"

	"github.com/podpivasiki/musicbridge/internal/config"
	"github.com/podpivasiki/musicbridge/internal/models"
	"github.com/podpivasiki/musicbridge/internal/provider"
	"github.com/podpivasiki/musicbridge/internal/storage"
)

type AuthHandler struct {
	cfg      *config.Config
	db       *storage.DB
	registry *provider.Registry

	regRL *rateLimiter

	stateMu    sync.Mutex
	oauthState map[string]stateEntry
}

type stateEntry struct {
	userID    uint
	createdAt time.Time
}

func NewAuthHandler(cfg *config.Config, db *storage.DB, registry *provider.Registry) *AuthHandler {
	h := &AuthHandler{
		cfg:        cfg,
		db:         db,
		registry:   registry,
		regRL:      newRateLimiter(5, time.Minute),
		oauthState: make(map[string]stateEntry),
	}
	go h.cleanupStates()
	return h
}

func (h *AuthHandler) cleanupStates() {
	ticker := time.NewTicker(5 * time.Minute)
	for range ticker.C {
		h.stateMu.Lock()
		for k, v := range h.oauthState {
			if time.Since(v.createdAt) > 10*time.Minute {
				delete(h.oauthState, k)
			}
		}
		h.stateMu.Unlock()
	}
}

func (h *AuthHandler) AuthenticatedRoutes() chi.Router {
	r := chi.NewRouter()

	r.Get("/status", h.Status)
	r.Get("/{provider}/url", h.GetAuthURL)
	r.Post("/{provider}/callback", h.HandleCallback)

	return r
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	ip := extractIP(r)
	if !h.regRL.allow(ip) {
		w.Header().Set("Retry-After", "60")
		writeError(w, http.StatusTooManyRequests, "too many registration attempts")
		return
	}

	user, err := h.db.CreateUser()
	if err != nil {
		log.Printf("create user: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to create user")
		return
	}

	tokenStr, err := h.generateJWT(user.ID)
	if err != nil {
		log.Printf("generate jwt: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to generate token")
		return
	}

	writeJSON(w, http.StatusCreated, models.AuthResponse{
		Token:  tokenStr,
		UserID: user.ID,
	})
}

func (h *AuthHandler) GetAuthURL(w http.ResponseWriter, r *http.Request) {
	providerName := chi.URLParam(r, "provider")
	p, ok := h.registry.Get(providerName)
	if !ok {
		writeError(w, http.StatusBadRequest, "unknown provider")
		return
	}

	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	state := generateState()

	h.stateMu.Lock()
	h.oauthState[state] = stateEntry{userID: userID, createdAt: time.Now()}
	h.stateMu.Unlock()

	url := p.AuthURL(state)
	writeJSON(w, http.StatusOK, map[string]string{"url": url, "state": state})
}

func (h *AuthHandler) HandleCallback(w http.ResponseWriter, r *http.Request) {
	providerName := chi.URLParam(r, "provider")
	p, ok := h.registry.Get(providerName)
	if !ok {
		writeError(w, http.StatusBadRequest, "unknown provider")
		return
	}

	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var body struct {
		Code  string `json:"code"`
		State string `json:"state"`
	}
	if err := decodeJSON(r, &body); err != nil || body.Code == "" || body.State == "" {
		writeError(w, http.StatusBadRequest, "code and state are required")
		return
	}

	h.stateMu.Lock()
	entry, exists := h.oauthState[body.State]
	if exists {
		delete(h.oauthState, body.State)
	}
	h.stateMu.Unlock()

	if !exists || entry.userID != userID || time.Since(entry.createdAt) > 10*time.Minute {
		writeError(w, http.StatusBadRequest, "invalid or expired oauth state")
		return
	}

	accessToken, refreshToken, err := p.ExchangeCode(r.Context(), body.Code)
	if err != nil {
		log.Printf("exchange code for %s: %v", providerName, err)
		writeError(w, http.StatusBadGateway, "failed to exchange auth code")
		return
	}

	ut := &models.UserToken{
		UserID:       userID,
		Provider:     providerName,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresAt:    time.Now().Add(1 * time.Hour),
	}
	if err := h.db.SaveUserToken(ut); err != nil {
		log.Printf("save user token: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to save token")
		return
	}

	writeJSON(w, http.StatusOK, models.AuthResponse{
		UserID:    userID,
		Provider:  providerName,
		Connected: true,
	})
}

func (h *AuthHandler) Status(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	yandexToken, _ := h.db.GetUserToken(userID, "yandex")
	spotifyToken, _ := h.db.GetUserToken(userID, "spotify")

	writeJSON(w, http.StatusOK, models.UserStatusResponse{
		UserID:           userID,
		YandexConnected:  yandexToken != nil,
		SpotifyConnected: spotifyToken != nil,
	})
}

func (h *AuthHandler) generateJWT(userID uint) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(h.cfg.JWT.Expiry).Unix(),
		"iat":     time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(h.cfg.JWT.Secret))
}

func generateState() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
