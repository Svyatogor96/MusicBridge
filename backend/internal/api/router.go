package api

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"github.com/podpivasiki/musicbridge/internal/config"
	"github.com/podpivasiki/musicbridge/internal/export"
	"github.com/podpivasiki/musicbridge/internal/provider"
	"github.com/podpivasiki/musicbridge/internal/storage"
	"github.com/podpivasiki/musicbridge/internal/transfer"
)

func NewRouter(
	cfg *config.Config,
	db *storage.DB,
	registry *provider.Registry,
	transferSvc *transfer.Service,
	exportSvc *export.Service,
) http.Handler {
	r := chi.NewRouter()

	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(chimw.Timeout(60 * time.Second))
	r.Use(RateLimit(120))
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   cfg.Server.AllowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		ExposedHeaders:   []string{"Content-Disposition"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	authHandler := NewAuthHandler(cfg, db, registry)
	transferHandler := NewTransferHandler(db, registry, transferSvc)
	exportHandler := NewExportHandler(db, registry, exportSvc)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/auth/register", authHandler.Register)

		r.Group(func(r chi.Router) {
			r.Use(AuthMiddleware(cfg.JWT))

			r.Mount("/auth", authHandler.AuthenticatedRoutes())
			r.Mount("/transfer", transferHandler.Routes())
			r.Mount("/export", exportHandler.Routes())
		})
	})

	return r
}
