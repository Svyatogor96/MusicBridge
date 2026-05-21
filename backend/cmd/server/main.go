package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/podpivasiki/musicbridge/internal/api"
	"github.com/podpivasiki/musicbridge/internal/config"
	"github.com/podpivasiki/musicbridge/internal/export"
	"github.com/podpivasiki/musicbridge/internal/matching"
	"github.com/podpivasiki/musicbridge/internal/provider"
	"github.com/podpivasiki/musicbridge/internal/provider/spotify"
	"github.com/podpivasiki/musicbridge/internal/provider/yandex"
	"github.com/podpivasiki/musicbridge/internal/storage"
	"github.com/podpivasiki/musicbridge/internal/transfer"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	db, err := storage.NewPostgres(cfg.DB)
	if err != nil {
		log.Fatalf("connect to database: %v", err)
	}
	defer db.Close()

	if err := db.AutoMigrate(); err != nil {
		log.Fatalf("auto migrate: %v", err)
	}
	log.Println("database migrated successfully")

	registry := provider.NewRegistry()
	registry.Register(yandex.New(cfg.Yandex))
	registry.Register(spotify.New(cfg.Spotify))

	matcher := matching.NewMatcher(db)
	transferSvc := transfer.NewService(db, registry, matcher)
	exportSvc := export.NewService()

	router := api.NewRouter(cfg, db, registry, transferSvc, exportSvc)

	srv := &http.Server{
		Addr:         cfg.ListenAddr(),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	go func() {
		log.Printf("server starting on %s", cfg.ListenAddr())
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("server forced to shutdown: %v", err)
	}
	log.Println("server stopped")
}
