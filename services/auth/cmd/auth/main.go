// Command auth runs the auth service: account management and authentication
// over HTTP, with account events published to Kafka.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/in-th3-l00p/rlxmedia/services/auth/internal/config"
	"github.com/in-th3-l00p/rlxmedia/services/auth/internal/database"
	"github.com/in-th3-l00p/rlxmedia/services/auth/internal/events"
	"github.com/in-th3-l00p/rlxmedia/services/auth/internal/handlers"
	"github.com/in-th3-l00p/rlxmedia/services/auth/internal/repositories"
	"github.com/in-th3-l00p/rlxmedia/services/auth/internal/services"
)

func main() {
	if err := run(); err != nil {
		slog.Error("auth service stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	connectCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
	db, err := database.Connect(connectCtx, cfg.DatabaseURL)
	cancel()
	if err != nil {
		return err
	}
	if err := database.Migrate(cfg.DatabaseURL); err != nil {
		return err
	}

	store := repositories.NewStore(db)
	tokens := services.NewTokenService(cfg.JWTSecret, cfg.AccessTokenTTL)
	authService := services.NewAuthService(store, tokens, cfg.RefreshTokenTTL)
	userService := services.NewUserService(store)

	if cfg.AdminEmail != "" {
		created, err := authService.EnsureAdmin(ctx, cfg.AdminEmail, cfg.AdminPassword)
		if err != nil {
			return err
		}
		if created {
			slog.Info("created the first administrator", "email", cfg.AdminEmail)
		}
	}

	var wg sync.WaitGroup
	relay := events.NewRelay(store, cfg.KafkaBrokers)
	wg.Go(func() { relay.Run(ctx) })

	gin.SetMode(gin.ReleaseMode)
	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handlers.New(authService, userService, services.NewFollowService(store), tokens).Router(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	serverErr := make(chan error, 1)
	go func() { serverErr <- server.ListenAndServe() }()
	slog.Info("auth service listening", "port", cfg.Port)

	select {
	case err := <-serverErr:
		stop()
		wg.Wait()
		return err
	case <-ctx.Done():
	}

	slog.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	err = server.Shutdown(shutdownCtx)
	wg.Wait()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}
