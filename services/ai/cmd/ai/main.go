// Command ai runs the AI service: generation jobs for a brand's images,
// videos, voice, subtitles and cutouts, sent to the configured providers by
// background workers, and the assistant's conversations with Claude, which
// can use the tools of the configured MCP servers, with job and conversation
// events published to Kafka and the brand events consumed from it.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/assistant"
	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/config"
	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/database"
	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/events"
	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/handlers"
	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/mcpclient"
	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/media"
	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/providers"
	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/repositories"
	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/services"
	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/storage"
)

func main() {
	if err := run(); err != nil {
		slog.Error("ai service stopped", "error", err)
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
	files, err := storage.New(cfg.ResultDir)
	if err != nil {
		return err
	}
	sources, err := storage.New(filepath.Join(cfg.ResultDir, "sources"))
	if err != nil {
		return err
	}
	if cfg.SubtitleProvider != "" {
		// Subtitles need FFmpeg; better to stop now than to fail every job.
		if _, err := exec.LookPath(cfg.FFmpegPath); err != nil {
			return fmt.Errorf("SUBTITLE_PROVIDER is set but FFmpeg was not found at %q: %w", cfg.FFmpegPath, err)
		}
	}
	set := providerSet(cfg)
	queue := services.NewQueue()
	jobs := services.NewJobService(store, files, sources, set, queue)
	for _, cp := range jobs.Capabilities() {
		slog.Info("generation", "kind", cp.Kind, "configured", cp.Configured, "provider", cp.Provider)
	}
	worker := services.NewWorker(store, files, sources, set, queue, media.FFmpeg{Path: cfg.FFmpegPath}, cfg.JobTimeout)
	if err := worker.Recover(ctx); err != nil {
		return err
	}

	var model assistant.Model
	if cfg.Assistant.APIKey != "" {
		model = assistant.NewClaude(cfg.Assistant.APIKey, cfg.Assistant.BaseURL, cfg.Assistant.Model)
	}
	var servers services.ToolServers
	var mcp *mcpclient.Client
	if len(cfg.Assistant.MCPServers) > 0 {
		mcp = mcpclient.New(cfg.Assistant.MCPServers, cfg.Assistant.MCPTimeout)
		servers = mcp
	}
	chats := services.NewAssistantService(ctx, store, model, cfg.Assistant.Model, cfg.Assistant.Timeout, servers)
	slog.Info("assistant", "configured", model != nil, "model", cfg.Assistant.Model, "mcp_servers", len(cfg.Assistant.MCPServers))
	if err := chats.Recover(ctx); err != nil {
		return err
	}

	var wg sync.WaitGroup
	relay := events.NewRelay(store, cfg.KafkaBrokers)
	wg.Go(func() { relay.Run(ctx) })
	brands := events.NewConsumer(cfg.KafkaBrokers, events.GroupBrands, services.NewBrandSync(store))
	wg.Go(func() { brands.Run(ctx) })
	for range cfg.Workers {
		wg.Go(func() { worker.Run(ctx) })
	}
	wg.Go(func() { worker.RunCleanup(ctx) })
	if mcp != nil {
		wg.Go(func() { mcp.Run(ctx) })
	}

	gin.SetMode(gin.ReleaseMode)
	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handlers.New(jobs, chats, tokens).Router(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	serverErr := make(chan error, 1)
	go func() { serverErr <- server.ListenAndServe() }()
	slog.Info("ai service listening", "port", cfg.Port)

	select {
	case err := <-serverErr:
		stop()
		wg.Wait()
		chats.Wait()
		return err
	case <-ctx.Done():
	}

	slog.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	err = server.Shutdown(shutdownCtx)
	wg.Wait()
	chats.Wait()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

// providerSet builds the generator of each configured kind.
func providerSet(cfg *config.Config) *providers.Set {
	openai := &providers.OpenAI{
		APIKey:        cfg.OpenAI.APIKey,
		BaseURL:       cfg.OpenAI.BaseURL,
		ImageModel:    cfg.OpenAI.ImageModel,
		VideoModel:    cfg.OpenAI.VideoModel,
		VoiceModel:    cfg.OpenAI.VoiceModel,
		SubtitleModel: cfg.OpenAI.SubtitleModel,
	}
	byKind := map[string]providers.Provider{}
	if cfg.ImageProvider == "openai" {
		byKind[models.KindImage] = providers.Provider{Name: "openai", Generator: openai.Images()}
	}
	if cfg.VideoProvider == "openai" {
		byKind[models.KindVideo] = providers.Provider{Name: "openai", Generator: openai.Videos()}
	}
	if cfg.VoiceProvider == "openai" {
		byKind[models.KindVoice] = providers.Provider{Name: "openai", Generator: openai.Voices()}
	}
	if cfg.SubtitleProvider == "openai" {
		byKind[models.KindSubtitles] = providers.Provider{Name: "openai", Generator: openai.Subtitles()}
	}
	if cfg.CutoutProvider == "removebg" {
		removeBG := &providers.RemoveBG{APIKey: cfg.RemoveBG.APIKey, BaseURL: cfg.RemoveBG.BaseURL, Size: cfg.RemoveBG.Size}
		byKind[models.KindCutout] = providers.Provider{Name: "removebg", Generator: removeBG.Cutouts()}
	}
	return providers.NewSet(byKind)
}
