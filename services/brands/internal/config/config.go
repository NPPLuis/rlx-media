// Package config reads the service configuration from the environment.
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config is the validated configuration of the brands service.
type Config struct {
	Port         string
	DatabaseURL  string
	KafkaBrokers []string
	JWTSecret    string
	// StorageDir holds the uploaded files, each named by a UUID.
	StorageDir     string
	MaxUploadBytes int64
	MaxLogoBytes   int64
	// FFprobePath and FFmpegPath name the media tools, by path or by a name
	// on the PATH. Both must exist.
	FFprobePath string
	FFmpegPath  string
}

// Load reads the configuration and fails when a required value is missing.
func Load() (*Config, error) {
	cfg := &Config{
		Port:         env("PORT", "8082"),
		DatabaseURL:  os.Getenv("DATABASE_URL"),
		KafkaBrokers: splitList(env("KAFKA_BROKERS", "localhost:29092")),
		JWTSecret:    os.Getenv("JWT_SECRET"),
		StorageDir:   os.Getenv("STORAGE_DIR"),
		FFprobePath:  env("FFPROBE_PATH", "ffprobe"),
		FFmpegPath:   env("FFMPEG_PATH", "ffmpeg"),
	}

	var err error
	if cfg.MaxUploadBytes, err = size("MAX_UPLOAD_BYTES", 100<<20); err != nil {
		return nil, err
	}
	if cfg.MaxLogoBytes, err = size("MAX_LOGO_BYTES", 5<<20); err != nil {
		return nil, err
	}

	if cfg.DatabaseURL == "" {
		return nil, errors.New("DATABASE_URL is required")
	}
	if len(cfg.JWTSecret) < 32 {
		return nil, errors.New("JWT_SECRET is required and must be at least 32 characters")
	}
	if cfg.StorageDir == "" {
		return nil, errors.New("STORAGE_DIR is required")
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

func size(key string, fallback int64) (int64, error) {
	v := os.Getenv(key)
	if v == "" {
		return fallback, nil
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("%s must be a positive number of bytes, got %q", key, v)
	}
	return n, nil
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
