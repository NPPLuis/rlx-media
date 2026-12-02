// Package databasetest gives tests a real, migrated PostgreSQL database.
//
// Tests that need one call Open. It reads TEST_DATABASE_URL, creates a new
// database next to the one the URL names, applies the migrations and drops
// the database when the test ends, so the data behind the URL is never
// touched. Without TEST_DATABASE_URL the test is skipped.
package databasetest

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/url"
	"os"
	"testing"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/in-th3-l00p/rlxmedia/services/designs/internal/database"
)

// EnvVar names the connection URL of a server the tests may create
// databases on. The role needs the CREATEDB privilege.
const EnvVar = "TEST_DATABASE_URL"

// Open returns a handle to a fresh database with every migration applied.
func Open(t testing.TB) *gorm.DB {
	t.Helper()
	base := os.Getenv(EnvVar)
	if base == "" {
		t.Skip(EnvVar + " is not set; skipping a test that needs PostgreSQL")
	}

	admin, err := gorm.Open(postgres.Open(base), &gorm.Config{Logger: logger.Discard})
	if err != nil {
		t.Fatalf("connect to %s: %v", EnvVar, err)
	}
	adminSQL, err := admin.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { adminSQL.Close() })

	suffix := make([]byte, 6)
	if _, err := rand.Read(suffix); err != nil {
		t.Fatal(err)
	}
	// The name is generated here, never taken from input, so quoting it as an
	// identifier is enough.
	name := "designs_test_" + hex.EncodeToString(suffix)
	if err := admin.Exec(`CREATE DATABASE "` + name + `"`).Error; err != nil {
		t.Fatalf("create test database: %v", err)
	}
	t.Cleanup(func() {
		if err := admin.Exec(`DROP DATABASE IF EXISTS "` + name + `" WITH (FORCE)`).Error; err != nil {
			t.Errorf("drop test database %s: %v", name, err)
		}
	})

	u, err := url.Parse(base)
	if err != nil {
		t.Fatalf("parse %s: %v", EnvVar, err)
	}
	u.Path = "/" + name
	testURL := u.String()

	if err := database.Migrate(testURL); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	db, err := database.Connect(ctx, testURL)
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	// Registered after the drop, so it runs before it.
	t.Cleanup(func() { sqlDB.Close() })
	return db
}
