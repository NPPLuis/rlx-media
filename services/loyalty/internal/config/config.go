// Package config reads the service configuration from the environment.
package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
)

// Config is the validated configuration of the loyalty service.
type Config struct {
	Port         string
	DatabaseURL  string
	KafkaBrokers []string
	JWTSecret    string
	// CardTokenSecret signs the tokens that open a customer's own card.
	// Changing it stops every link customers already have.
	CardTokenSecret string
	// StorageDir holds the images of the cards, each named by a UUID.
	StorageDir string
	// PublicURL is the address of the web app, where customers open their
	// cards and the wallets load the pictures from.
	PublicURL string
	// GoogleWallet is nil when it is not configured.
	GoogleWallet *GoogleWallet
	// AppleWallet is nil when it is not configured.
	AppleWallet *AppleWallet
}

// GoogleWallet is what the service needs to put cards into Google Wallet.
type GoogleWallet struct {
	IssuerID string
	// Credentials is the JSON key file of a service account.
	Credentials []byte
}

// AppleWallet is what the service needs to sign cards for Apple Wallet.
type AppleWallet struct {
	PassTypeID, TeamID string
	// Certificate and WWDR are PEM or .cer files, and Key is PEM without a
	// password.
	Certificate, Key, WWDR []byte
}

// Load reads the configuration and fails when a required value is missing.
func Load() (*Config, error) {
	cfg := &Config{
		Port:            env("PORT", "8088"),
		DatabaseURL:     os.Getenv("DATABASE_URL"),
		KafkaBrokers:    splitList(env("KAFKA_BROKERS", "localhost:29092")),
		JWTSecret:       os.Getenv("JWT_SECRET"),
		CardTokenSecret: os.Getenv("CARD_TOKEN_SECRET"),
		StorageDir:      os.Getenv("STORAGE_DIR"),
		PublicURL:       strings.TrimRight(env("PUBLIC_URL", "http://localhost:3000"), "/"),
	}
	if cfg.DatabaseURL == "" {
		return nil, errors.New("DATABASE_URL is required")
	}
	if len(cfg.JWTSecret) < 32 {
		return nil, errors.New("JWT_SECRET is required and must be at least 32 characters")
	}
	if len(cfg.CardTokenSecret) < 32 {
		return nil, errors.New("CARD_TOKEN_SECRET is required and must be at least 32 characters")
	}
	if cfg.StorageDir == "" {
		return nil, errors.New("STORAGE_DIR is required")
	}
	if u, err := url.Parse(cfg.PublicURL); err != nil || u.Host == "" || u.Scheme != "http" && u.Scheme != "https" {
		return nil, errors.New("PUBLIC_URL must be an address that starts with http:// or https://")
	}
	if len(cfg.KafkaBrokers) == 0 {
		return nil, errors.New("KAFKA_BROKERS must list at least one broker")
	}
	if err := cfg.loadWallets(); err != nil {
		return nil, err
	}
	return cfg, nil
}

// loadWallets reads the keys of the wallets. A wallet with none of its
// variables is off. One with only some of them is a mistake, and so is an
// address the wallets cannot load the pictures from.
func (cfg *Config) loadWallets() error {
	google, err := readFiles([]string{"GOOGLE_WALLET_ISSUER_ID"}, []string{"GOOGLE_WALLET_CREDENTIALS_FILE"})
	if err != nil {
		return err
	}
	if google != nil {
		cfg.GoogleWallet = &GoogleWallet{IssuerID: os.Getenv("GOOGLE_WALLET_ISSUER_ID"), Credentials: google["GOOGLE_WALLET_CREDENTIALS_FILE"]}
	}
	apple, err := readFiles([]string{"APPLE_PASS_TYPE_ID", "APPLE_TEAM_ID"}, []string{"APPLE_PASS_CERT_FILE", "APPLE_PASS_KEY_FILE", "APPLE_WWDR_CERT_FILE"})
	if err != nil {
		return err
	}
	if apple != nil {
		cfg.AppleWallet = &AppleWallet{
			PassTypeID: os.Getenv("APPLE_PASS_TYPE_ID"), TeamID: os.Getenv("APPLE_TEAM_ID"),
			Certificate: apple["APPLE_PASS_CERT_FILE"], Key: apple["APPLE_PASS_KEY_FILE"], WWDR: apple["APPLE_WWDR_CERT_FILE"],
		}
	}
	if (cfg.GoogleWallet != nil || cfg.AppleWallet != nil) && !strings.HasPrefix(cfg.PublicURL, "https://") {
		return errors.New("PUBLIC_URL must start with https:// when a wallet is configured: the wallets load pictures and changes from there")
	}
	return nil
}

// readFiles returns the content of the files the variables in files name, nil
// when none of the variables is set. The ones in values have to be set too.
func readFiles(values, files []string) (map[string][]byte, error) {
	var missing []string
	all := append(append([]string{}, values...), files...)
	for _, key := range all {
		if os.Getenv(key) == "" {
			missing = append(missing, key)
		}
	}
	if len(missing) == len(all) {
		return nil, nil
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("%s must be set too, or none of %s", strings.Join(missing, " and "), strings.Join(all, ", "))
	}
	content := make(map[string][]byte, len(files))
	for _, key := range files {
		data, err := os.ReadFile(os.Getenv(key))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", key, err)
		}
		content[key] = data
	}
	return content, nil
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func splitList(v string) []string {
	var out []string
	for _, part := range strings.Split(v, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}
