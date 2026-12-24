package config

import (
	"slices"
	"strings"
	"testing"
)

const (
	jwtSecret  = "jwt-secret-0123456789abcdef0123456789"
	cardSecret = "card-secret-0123456789abcdef0123456789"
)

// set makes env the only configuration the test sees.
func set(t *testing.T, env map[string]string) {
	t.Helper()
	for _, key := range []string{"PORT", "DATABASE_URL", "KAFKA_BROKERS", "JWT_SECRET", "CARD_TOKEN_SECRET", "STORAGE_DIR", "PUBLIC_URL"} {
		t.Setenv(key, env[key])
	}
}

func valid() map[string]string {
	return map[string]string{
		"DATABASE_URL":      "postgres://loyalty:loyalty@localhost:5440/loyalty",
		"JWT_SECRET":        jwtSecret,
		"CARD_TOKEN_SECRET": cardSecret,
		"STORAGE_DIR":       "/data",
	}
}

func TestLoad(t *testing.T) {
	env := valid()
	set(t, env)
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != "8088" || !slices.Equal(cfg.KafkaBrokers, []string{"localhost:29092"}) ||
		cfg.JWTSecret != jwtSecret || cfg.CardTokenSecret != cardSecret || cfg.StorageDir != "/data" || cfg.PublicURL != "http://localhost:3000" {
		t.Fatalf("config = %+v", cfg)
	}

	env["PORT"], env["KAFKA_BROKERS"], env["PUBLIC_URL"] = "9000", "kafka-1:9092, kafka-2:9092,", "https://cards.example.com/"
	set(t, env)
	if cfg, err = Load(); err != nil || cfg.Port != "9000" || cfg.PublicURL != "https://cards.example.com" || !slices.Equal(cfg.KafkaBrokers, []string{"kafka-1:9092", "kafka-2:9092"}) {
		t.Fatalf("config = %+v, %v", cfg, err)
	}
}

func TestLoadRefuses(t *testing.T) {
	tests := []struct{ name, key, value string }{
		{"no database", "DATABASE_URL", ""},
		{"no JWT secret", "JWT_SECRET", ""},
		{"short JWT secret", "JWT_SECRET", "short"},
		{"no card secret", "CARD_TOKEN_SECRET", ""},
		{"short card secret", "CARD_TOKEN_SECRET", strings.Repeat("a", 31)},
		{"no broker", "KAFKA_BROKERS", " , "},
		{"nowhere to store images", "STORAGE_DIR", ""},
		{"public address without a scheme", "PUBLIC_URL", "cards.example.com"},
		{"public address of another kind", "PUBLIC_URL", "ftp://cards.example.com"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := valid()
			env[tt.key] = tt.value
			set(t, env)
			_, err := Load()
			if err == nil || !strings.Contains(err.Error(), tt.key) {
				t.Fatalf("err = %v, want one that names %s", err, tt.key)
			}
			if tt.value != "" && strings.Contains(err.Error(), tt.value) && strings.HasSuffix(tt.key, "_SECRET") {
				t.Fatalf("the error shows the secret: %v", err)
			}
		})
	}
}
