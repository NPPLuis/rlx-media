// Package config reads the service configuration from the environment.
package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Config is the validated configuration of the video service.
type Config struct {
	Port         string
	DatabaseURL  string
	KafkaBrokers []string
	JWTSecret    string
	// ExportDir holds the exports' source files and rendered videos.
	ExportDir string
	// FFmpegPath names FFmpeg, by path or by a name on the PATH.
	FFmpegPath string
	// FontDir holds Geist-Regular.ttf and Geist-SemiBold.ttf, the fonts of
	// the texts.
	FontDir string
	// ExportWorkers is how many exports render at once.
	ExportWorkers int
	// ExportTimeout caps one render.
	ExportTimeout time.Duration
}

// Load reads the configuration and fails when a required value is missing.
func Load() (*Config, error) {
	cfg := &Config{
		Port:         env("PORT", "8086"),
		DatabaseURL:  os.Getenv("DATABASE_URL"),
		KafkaBrokers: splitList(env("KAFKA_BROKERS", "localhost:29092")),
		JWTSecret:    os.Getenv("JWT_SECRET"),
		ExportDir:    os.Getenv("EXPORT_DIR"),
		FFmpegPath:   env("FFMPEG_PATH", "ffmpeg"),
		FontDir:      env("FONT_DIR", "fonts"),
	}
	var err error
	if cfg.ExportWorkers, err = positive("EXPORT_WORKERS", 1, 16); err != nil {
		return nil, err
	}
	minutes, err := positive("EXPORT_TIMEOUT_MINUTES", 60, 24*60)
	if err != nil {
		return nil, err
	}
	cfg.ExportTimeout = time.Duration(minutes) * time.Minute
	if cfg.DatabaseURL == "" {
		return nil, errors.New("DATABASE_URL is required")
	}
	if len(cfg.JWTSecret) < 32 {
		return nil, errors.New("JWT_SECRET is required and must be at least 32 characters")
	}
	if len(cfg.KafkaBrokers) == 0 {
		return nil, errors.New("KAFKA_BROKERS must list at least one broker")
	}
	if cfg.ExportDir == "" {
		return nil, errors.New("EXPORT_DIR is required")
	}
	// The font paths go into FFmpeg filter options, which cannot hold a
	// single quote.
	if strings.Contains(cfg.FontDir, "'") {
		return nil, errors.New("FONT_DIR must not contain a single quote")
	}
	for _, name := range []string{"Geist-Regular.ttf", "Geist-SemiBold.ttf"} {
		if _, err := os.Stat(filepath.Join(cfg.FontDir, name)); err != nil {
			return nil, fmt.Errorf("FONT_DIR %q must hold %s: %w", cfg.FontDir, name, err)
		}
	}
	return cfg, nil
}

// positive reads a whole number from 1 to max.
func positive(key string, fallback, max int) (int, error) {
	v := os.Getenv(key)
	if v == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 || n > max {
		return 0, fmt.Errorf("%s must be a whole number from 1 to %d, got %q", key, max, v)
	}
	return n, nil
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
