// Command loyalty runs the loyalty service: the loyalty cards brands give
// their customers, over HTTP, with the brands and their members consumed
// from Kafka.
package main

import (
	"context"
	"errors"
	"fmt"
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
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/wallet/apple"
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
	connected, err := newWallets(cfg)
	if err != nil {
		return err
	}
	queue := connected.Queue()
	programs := services.NewProgramService(store, queue)
	pictures := services.NewPictureService(store, files, queue)
	cards := services.NewCardService(store, cardTokens, queue)
	wallets := services.NewWalletService(store, cardTokens, addresses, pictures, connected)
	team := services.NewTeamService(store, addresses)

	var wg sync.WaitGroup
	consumer := events.NewConsumer(cfg.KafkaBrokers, services.NewBrandSync(store, queue))
	wg.Go(func() { consumer.Run(ctx) })
	retention := services.NewRetention(store, files, queue)
	wg.Go(func() { retention.Run(ctx) })
	for _, worker := range wallets.Workers() {
		wg.Go(func() { worker.Run(ctx) })
	}

	gin.SetMode(gin.ReleaseMode)
	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handlers.New(programs, pictures, cards, wallets, team, tokens, addresses).Router(),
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

// appleWallet signs passes and tells the devices that hold them.
type appleWallet struct {
	*apple.Issuer
	*apple.Pusher
}

// newWallets connects the wallets that are configured. The others stay nil: an
// interface that holds a nil client would not be.
func newWallets(cfg *config.Config) (services.Wallets, error) {
	var wallets services.Wallets
	if g := cfg.GoogleWallet; g != nil {
		client, err := google.New(g.IssuerID, g.Credentials, &http.Client{Timeout: 20 * time.Second})
		if err != nil {
			return wallets, err
		}
		wallets.Google = client
	}
	if a := cfg.AppleWallet; a != nil {
		issuer, err := apple.New(a.PassTypeID, a.TeamID, a.Certificate, a.Key, a.WWDR)
		if err != nil {
			return wallets, err
		}
		if left := time.Until(issuer.Expires()); left <= 0 {
			return wallets, fmt.Errorf("the certificate for Apple Wallet expired on %s", issuer.Expires().Format(time.DateOnly))
		} else if left < 30*24*time.Hour {
			slog.Warn("the certificate for Apple Wallet expires soon", "on", issuer.Expires().Format(time.DateOnly))
		}
		wallets.Apple = appleWallet{issuer, issuer.Pusher()}
	}
	slog.Info("wallets", "google", wallets.Google != nil, "apple", wallets.Apple != nil)
	return wallets, nil
}
