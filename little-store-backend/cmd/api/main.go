package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/william-franco/little-store-backend/internal/auth"
	"github.com/william-franco/little-store-backend/internal/config"
	"github.com/william-franco/little-store-backend/internal/database"
	"github.com/william-franco/little-store-backend/internal/handler"
	"github.com/william-franco/little-store-backend/internal/middleware"
	"github.com/william-franco/little-store-backend/internal/router"
	"github.com/william-franco/little-store-backend/internal/store"
)

// @title           Little Store API
// @version         1.0
// @description     Backend Go do Little Store (paridade com LittleStoreBackend .NET).
// @BasePath        /
// @securityDefinitions.apikey BearerAuth
// @in                         header
// @name                       Authorization
func main() {
	cfg := config.Load()
	log := middleware.NewLogger(cfg.LogFormat)
	ctx := context.Background()

	db, err := database.Open(cfg.DatabasePath)
	if err != nil {
		log.Error("banco indisponível", slog.Any("err", err))
		os.Exit(1)
	}
	defer db.Close()

	if err := database.Migrate(ctx, db); err != nil {
		log.Error("migração falhou", slog.Any("err", err))
		os.Exit(1)
	}
	s := store.New(db)
	if err := s.SeedProducts(ctx); err != nil {
		log.Error("seed falhou", slog.Any("err", err))
		os.Exit(1)
	}

	tokens := auth.NewTokens(cfg.JWTKey, cfg.JWTIssuer, cfg.JWTAudience, cfg.JWTExpiresMinutes, cfg.RefreshExpiresDays)
	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router.New(cfg, log, handler.New(s, tokens), tokens),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Info("server start", slog.String("addr", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("server stopped", slog.Any("err", err))
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("shutdown", slog.Any("err", err))
	}
}
