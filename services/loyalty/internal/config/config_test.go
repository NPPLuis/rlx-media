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
	for _, key := range []string{"PORT", "DATABASE_URL", "KAFKA_BROKERS", "JWT_SECRET", "CARD_TOKEN_SECRET"} {
		t.Setenv(key, env[key])
	}
}

func valid() map[string]string {
	return map[string]string{
		"DATABASE_URL":      "postgres://loyalty:loyalty@localhost:5440/loyalty",
		"JWT_SECRET":        jwtSecret,
		"CARD_TOKEN_SECRET": cardSecret,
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
		cfg.JWTSecret != jwtSecret || cfg.CardTokenSecret != cardSecret {
		t.Fatalf("config = %+v", cfg)
	}

	env["PORT"], env["KAFKA_BROKERS"] = "9000", "kafka-1:9092, kafka-2:9092,"
	set(t, env)
	if cfg, err = Load(); err != nil || cfg.Port != "9000" || !slices.Equal(cfg.KafkaBrokers, []string{"kafka-1:9092", "kafka-2:9092"}) {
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
			if tt.value != "" && strings.Contains(err.Error(), tt.value) && tt.key != "KAFKA_BROKERS" {
				t.Fatalf("the error shows the secret: %v", err)
			}
		})
	}
}
