// Command seed fills a running rlx media stack with sample accounts, brands,
// files, collaborators, designs, gallery templates and a loyalty card with
// customers. It goes through the services' HTTP APIs like any client, so every
// change emits its events. Running it again only adds what is missing and never
// changes what is already there.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"time"
)

// config is read from the same variables the web app uses.
type config struct {
	AuthURL    string
	BrandsURL  string
	DesignsURL string
	GalleryURL string
	LoyaltyURL string
	Password   string
}

func loadConfig() (config, error) {
	cfg := config{
		AuthURL:    env("AUTH_SERVICE_URL", "http://localhost:8081"),
		BrandsURL:  env("BRANDS_SERVICE_URL", "http://localhost:8082"),
		DesignsURL: env("DESIGNS_SERVICE_URL", "http://localhost:8083"),
		GalleryURL: env("GALLERY_SERVICE_URL", "http://localhost:8084"),
		LoyaltyURL: env("LOYALTY_SERVICE_URL", "http://localhost:8088"),
		Password:   env("SEED_PASSWORD", "sample-password"),
	}
	if n := len(cfg.Password); n < 8 || n > 72 {
		return cfg, errors.New("SEED_PASSWORD must be 8 to 72 characters")
	}
	return cfg, nil
}

func env(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return strings.TrimRight(v, "/")
	}
	return fallback
}

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	slog.SetDefault(logger)

	cfg, err := loadConfig()
	if err != nil {
		logger.Error("invalid configuration", "error", err)
		os.Exit(1)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	if err := checkHealth(ctx, cfg); err != nil {
		logger.Error("services not reachable; start the stack with devbox run up", "error", err)
		os.Exit(1)
	}
	if err := newSeeder(cfg).run(ctx); err != nil {
		logger.Error("seed failed", "error", err)
		os.Exit(1)
	}
	logger.Info("seed done", "accounts", len(accounts), "brands", len(brands))
}

func checkHealth(ctx context.Context, cfg config) error {
	for _, base := range []string{cfg.AuthURL, cfg.BrandsURL, cfg.DesignsURL, cfg.GalleryURL, cfg.LoyaltyURL} {
		ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		err := newClient(base).json(ctx, http.MethodGet, "/healthz", nil, nil)
		cancel()
		if err != nil {
			return fmt.Errorf("%s: %w", base, err)
		}
	}
	return nil
}
