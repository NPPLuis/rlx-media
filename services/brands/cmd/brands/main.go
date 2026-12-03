// Command brands runs the brands service: brand kits with their logos,
// colors, descriptions, files and collaborators, over HTTP, with brand
// events published to Kafka and account events consumed from it.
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

	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/config"
	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/database"
	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/events"
	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/handlers"
	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/media"
	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/repositories"
	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/services"
	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/storage"
)

func main() {
	if err := run(); err != nil {
		slog.Error("brands service stopped", "error", err)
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

	files, err := storage.New(cfg.StorageDir)
	if err != nil {
		return err
	}

	// Probing reads only the headers; a thumbnail decodes a few frames. A
	// minute is far more than either needs for an upload within the limit.
	tools, err := media.New(cfg.FFprobePath, cfg.FFmpegPath, time.Minute)
	if err != nil {
		return err
	}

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
	brands := services.NewBrandService(store, files, cfg.MaxLogoBytes)
	resources := services.NewResourceService(store, files, tools, cfg.MaxUploadBytes)
	folders := services.NewFolderService(store)
	collaborators := services.NewCollaboratorService(store)

	var wg sync.WaitGroup
	relay := events.NewRelay(store, cfg.KafkaBrokers)
	wg.Go(func() { relay.Run(ctx) })
	consumer := events.NewConsumer(cfg.KafkaBrokers, services.NewAccountSync(store, files))
	wg.Go(func() { consumer.Run(ctx) })
	// Files stored before the service probed media still lack their size or
	// length, which the video service needs before it offers them.
	wg.Go(func() {
		n, err := resources.ProbeExisting(ctx)
		if err != nil && ctx.Err() == nil {
			slog.Error("could not probe the stored files", "error", err)
		}
		if n > 0 {
			slog.Info("probed stored files", "files", n)
		}
	})

	gin.SetMode(gin.ReleaseMode)
	handler := handlers.New(brands, resources, folders, collaborators, tokens, handlers.Limits{
		MaxUploadBytes: cfg.MaxUploadBytes,
		MaxLogoBytes:   cfg.MaxLogoBytes,
	})
	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler.Router(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	serverErr := make(chan error, 1)
	go func() { serverErr <- server.ListenAndServe() }()
	slog.Info("brands service listening", "port", cfg.Port)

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
