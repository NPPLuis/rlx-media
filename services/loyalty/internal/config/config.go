// Package config reads the service configuration from the environment.
package config

import (
	"errors"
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
}

// Load reads the configuration and fails when a required value is missing.
func Load() (*Config, error) {
	cfg := &Config{
		Port:            env("PORT", "8088"),
		DatabaseURL:     os.Getenv("DATABASE_URL"),
		KafkaBrokers:    splitList(env("KAFKA_BROKERS", "localhost:29092")),
		JWTSecret:       os.Getenv("JWT_SECRET"),
		CardTokenSecret: os.Getenv("CARD_TOKEN_SECRET"),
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
	if len(cfg.KafkaBrokers) == 0 {
		return nil, errors.New("KAFKA_BROKERS must list at least one broker")
	}
	return cfg, nil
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
