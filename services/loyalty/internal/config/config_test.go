package config

import (
	"os"
	"path/filepath"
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
	for _, key := range []string{"PORT", "DATABASE_URL", "KAFKA_BROKERS", "JWT_SECRET", "CARD_TOKEN_SECRET", "STORAGE_DIR", "PUBLIC_URL", "GOOGLE_WALLET_ISSUER_ID", "GOOGLE_WALLET_CREDENTIALS_FILE",
		"APPLE_PASS_TYPE_ID", "APPLE_TEAM_ID", "APPLE_PASS_CERT_FILE", "APPLE_PASS_KEY_FILE", "APPLE_WWDR_CERT_FILE"} {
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
		cfg.JWTSecret != jwtSecret || cfg.CardTokenSecret != cardSecret || cfg.StorageDir != "/data" || cfg.PublicURL != "http://localhost:3000" || cfg.GoogleWallet != nil || cfg.AppleWallet != nil {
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

func TestLoadGoogleWallet(t *testing.T) {
	file := filepath.Join(t.TempDir(), "key.json")
	if err := os.WriteFile(file, []byte(`{"private_key": "secret"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	for name, tt := range map[string]struct{ issuer, file, public, problem string }{
		"both":                {"338800", file, "https://cards.example.com", ""},
		"neither":             {"", "", "", ""},
		"only the issuer":     {"338800", "", "https://cards.example.com", "GOOGLE_WALLET_CREDENTIALS_FILE must be set too"},
		"only the key":        {"", file, "https://cards.example.com", "GOOGLE_WALLET_ISSUER_ID must be set too"},
		"no such file":        {"338800", file + "x", "https://cards.example.com", "GOOGLE_WALLET_CREDENTIALS_FILE: open"},
		"pictures over http":  {"338800", file, "http://cards.example.com", "PUBLIC_URL must start with https://"},
		"pictures on my desk": {"338800", file, "", "PUBLIC_URL must start with https://"},
	} {
		t.Run(name, func(t *testing.T) {
			env := valid()
			env["GOOGLE_WALLET_ISSUER_ID"], env["GOOGLE_WALLET_CREDENTIALS_FILE"], env["PUBLIC_URL"] = tt.issuer, tt.file, tt.public
			set(t, env)
			cfg, err := Load()
			if tt.problem != "" {
				if err == nil || !strings.Contains(err.Error(), tt.problem) || strings.Contains(err.Error(), "secret") {
					t.Fatalf("err = %v, want %q", err, tt.problem)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := cfg.GoogleWallet; (got != nil) != (tt.issuer != "") || got != nil && (got.IssuerID != tt.issuer || !strings.Contains(string(got.Credentials), "private_key")) {
				t.Fatalf("Google Wallet = %+v", got)
			}
		})
	}
}

func TestLoadAppleWallet(t *testing.T) {
	dir := t.TempDir()
	env := valid()
	env["PUBLIC_URL"], env["APPLE_PASS_TYPE_ID"], env["APPLE_TEAM_ID"] = "https://cards.example.com", "pass.com.example.cards", "ABCDE12345"
	for key, name := range map[string]string{"APPLE_PASS_CERT_FILE": "cert", "APPLE_PASS_KEY_FILE": "key", "APPLE_WWDR_CERT_FILE": "wwdr"} {
		env[key] = filepath.Join(dir, name)
		if err := os.WriteFile(env[key], []byte(name), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	set(t, env)
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if a := cfg.AppleWallet; a.PassTypeID != "pass.com.example.cards" || a.TeamID != "ABCDE12345" || string(a.Certificate) != "cert" || string(a.Key) != "key" || string(a.WWDR) != "wwdr" {
		t.Fatalf("Apple Wallet = %+v", a)
	}
	env["APPLE_TEAM_ID"], env["APPLE_WWDR_CERT_FILE"] = "", ""
	set(t, env)
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "APPLE_TEAM_ID and APPLE_WWDR_CERT_FILE must be set too") {
		t.Fatalf("err = %v", err)
	}
}
