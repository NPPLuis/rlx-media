// Package database opens the PostgreSQL connection and applies migrations.
package database

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/migrations"
)

// Connect opens the database, retrying until it accepts connections or the
// context ends. The database container may still be starting when the
// service does.
func Connect(ctx context.Context, url string) (*gorm.DB, error) {
	var lastErr error
	for {
		db, err := gorm.Open(postgres.Open(url), &gorm.Config{
			Logger: logger.New(log.New(os.Stderr, "", log.LstdFlags), logger.Config{
				SlowThreshold:             200 * time.Millisecond,
				LogLevel:                  logger.Warn,
				IgnoreRecordNotFoundError: true,
				// A logged query shows no values: they include the
				// customers' first names.
				ParameterizedQueries: true,
			}),
			TranslateError: true,
			// Timestamps are UTC, at the precision PostgreSQL stores.
			NowFunc: func() time.Time { return time.Now().UTC().Truncate(time.Microsecond) },
		})
		if err == nil {
			sqlDB, dbErr := db.DB()
			if dbErr != nil {
				return nil, dbErr
			}
			if err = sqlDB.PingContext(ctx); err == nil {
				return db, nil
			}
			sqlDB.Close()
		}
		lastErr = err

		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("connect to database: %w", lastErr)
		case <-time.After(time.Second):
		}
	}
}

// Migrate applies every pending migration embedded in the binary.
func Migrate(url string) error {
	source, err := iofs.New(migrations.FS, ".")
	if err != nil {
		return fmt.Errorf("load migrations: %w", err)
	}
	m, err := migrate.NewWithSourceInstance("iofs", source, url)
	if err != nil {
		return fmt.Errorf("prepare migrations: %w", err)
	}
	defer m.Close()

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("apply migrations: %w", err)
	}
	return nil
}
