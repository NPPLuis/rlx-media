// Command gallery runs the gallery service: designs published as public
// templates, with likes and copy counts, over HTTP, with template events
// published to Kafka and account, brand and design events consumed from it.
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

	"github.com/in-th3-l00p/rlxmedia/services/gallery/internal/config"
	"github.com/in-th3-l00p/rlxmedia/services/gallery/internal/database"
	"github.com/in-th3-l00p/rlxmedia/services/gallery/internal/events"
	"github.com/in-th3-l00p/rlxmedia/services/gallery/internal/handlers"
	"github.com/in-th3-l00p/rlxmedia/services/gallery/internal/repositories"
	"github.com/in-th3-l00p/rlxmedia/services/gallery/internal/services"
)

func main() {
	if err := run(); err != nil {
		slog.Error("gallery service stopped", "error", err)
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
	tokens := services.NewTokenVerifier(cfg.JWTSecret)
	templates := services.NewTemplateService(store)

	var wg sync.WaitGroup
	relay := events.NewRelay(store, cfg.KafkaBrokers)
	wg.Go(func() { relay.Run(ctx) })
	consumer := events.NewConsumer(cfg.KafkaBrokers, services.NewEventSync(store))
	wg.Go(func() { consumer.Run(ctx) })

	gin.SetMode(gin.ReleaseMode)
	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handlers.New(templates, tokens).Router(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	serverErr := make(chan error, 1)
	go func() { serverErr <- server.ListenAndServe() }()
	slog.Info("gallery service listening", "port", cfg.Port)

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
