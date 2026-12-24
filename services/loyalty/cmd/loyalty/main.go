// Command loyalty runs the loyalty service: the loyalty cards brands give
// their customers, over HTTP, with the brands and their members consumed
// from Kafka.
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

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/config"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/database"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/events"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/handlers"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/repositories"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/services"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/storage"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/wallet/google"
)

func main() {
	if err := run(); err != nil {
		slog.Error("loyalty service stopped", "error", err)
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

	files, err := storage.New(cfg.StorageDir)
	if err != nil {
		return err
	}
	store := repositories.NewStore(db)
	tokens := services.NewTokenVerifier(cfg.JWTSecret)
	addresses := services.NewAddresses(cfg.PublicURL)
	cardTokens := services.NewCardTokens(cfg.CardTokenSecret)
	wallets, err := newWallets(cfg, store, cardTokens, addresses)
	if err != nil {
		return err
	}
	programs := services.NewProgramService(store, wallets.Queue())
	pictures := services.NewPictureService(store, files, wallets.Queue())
	cards := services.NewCardService(store, cardTokens, wallets.Queue())

	var wg sync.WaitGroup
	consumer := events.NewConsumer(cfg.KafkaBrokers, services.NewBrandSync(store, wallets.Queue()))
	wg.Go(func() { consumer.Run(ctx) })
	retention := services.NewRetention(store, files, wallets.Queue())
	wg.Go(func() { retention.Run(ctx) })
	for _, worker := range wallets.Workers() {
		wg.Go(func() { worker.Run(ctx) })
	}

	gin.SetMode(gin.ReleaseMode)
	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handlers.New(programs, pictures, cards, wallets, tokens, addresses).Router(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	serverErr := make(chan error, 1)
	go func() { serverErr <- server.ListenAndServe() }()
	slog.Info("loyalty service listening", "port", cfg.Port)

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

// newWallets connects the wallets that are configured.
func newWallets(cfg *config.Config, store *repositories.Store, tokens *services.CardTokens, addresses services.Addresses) (*services.WalletService, error) {
	// An interface that holds a nil client is not nil, so it is only set when
	// there is one.
	var googleWallet services.GoogleWallet
	if g := cfg.GoogleWallet; g != nil {
		client, err := google.New(g.IssuerID, g.Credentials, &http.Client{Timeout: 20 * time.Second})
		if err != nil {
			return nil, err
		}
		googleWallet = client
	}
	slog.Info("wallets", "google", googleWallet != nil)
	return services.NewWalletService(store, tokens, addresses, googleWallet), nil
}
