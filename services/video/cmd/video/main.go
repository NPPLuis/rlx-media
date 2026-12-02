// Command video runs the video service: the projects of the video editor,
// kept per brand, over HTTP, their exports rendered with FFmpeg in the
// background, with project and export events published to Kafka and the
// brand events consumed from it.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/in-th3-l00p/rlxmedia/services/video/internal/config"
	"github.com/in-th3-l00p/rlxmedia/services/video/internal/database"
	"github.com/in-th3-l00p/rlxmedia/services/video/internal/events"
	"github.com/in-th3-l00p/rlxmedia/services/video/internal/handlers"
	"github.com/in-th3-l00p/rlxmedia/services/video/internal/render"
	"github.com/in-th3-l00p/rlxmedia/services/video/internal/repositories"
	"github.com/in-th3-l00p/rlxmedia/services/video/internal/services"
	"github.com/in-th3-l00p/rlxmedia/services/video/internal/storage"
)

func main() {
	if err := run(); err != nil {
		slog.Error("video service stopped", "error", err)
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
	projects := services.NewProjectService(store)
	library := services.NewMediaService(store)

	files, err := storage.New(cfg.ExportDir)
	if err != nil {
		return err
	}
	renderer, err := render.New(cfg.FFmpegPath)
	if err != nil {
		return err
	}
	fonts := render.Fonts{
		Regular:  filepath.Join(cfg.FontDir, "Geist-Regular.ttf"),
		SemiBold: filepath.Join(cfg.FontDir, "Geist-SemiBold.ttf"),
	}
	if fonts.Regular, err = filepath.Abs(fonts.Regular); err != nil {
		return err
	}
	if fonts.SemiBold, err = filepath.Abs(fonts.SemiBold); err != nil {
		return err
	}
	queue := services.NewQueue()
	exports := services.NewExportService(store, files, queue)
	worker := services.NewExportWorker(store, files, renderer, fonts, queue, cfg.ExportTimeout)
	if err := worker.Recover(ctx); err != nil {
		return err
	}

	var wg sync.WaitGroup
	relay := events.NewRelay(store, cfg.KafkaBrokers)
	wg.Go(func() { relay.Run(ctx) })
	members := events.NewConsumer(cfg.KafkaBrokers, events.GroupMembers, services.NewMembershipSync(store))
	wg.Go(func() { members.Run(ctx) })
	media := events.NewConsumer(cfg.KafkaBrokers, events.GroupMedia, services.NewMediaSync(store))
	wg.Go(func() { media.Run(ctx) })
	for range cfg.ExportWorkers {
		wg.Go(func() { worker.Run(ctx) })
	}
	wg.Go(func() { worker.RunCleanup(ctx) })

	gin.SetMode(gin.ReleaseMode)
	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handlers.New(projects, library, exports, tokens).Router(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	serverErr := make(chan error, 1)
	go func() { serverErr <- server.ListenAndServe() }()
	slog.Info("video service listening", "port", cfg.Port)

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
