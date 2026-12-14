package postgres

import (
	"context"
	"fmt"

	"github.com/rs/zerolog"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/plugin/opentelemetry/tracing"
)

// Storage provides access to PostgreSQL database.
type Storage struct {
	DB     *gorm.DB
	logger *zerolog.Logger
}

// New creates a new PostgreSQL storage instance.
func New(ctx context.Context, logger *zerolog.Logger, dsn string) (*Storage, error) {
	const op = "storage.postgres.New"

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("%s: failed to open connect db: %w", op, err)
	}

	if err = db.Use(
		tracing.NewPlugin(tracing.WithoutMetrics()),
	); err != nil {
		return nil, fmt.Errorf("%s: failed to initialize GORM OpenTelemetry plugin: %w", op, err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("%s: failed to get sql db: %w", op, err)
	}

	if err = sqlDB.PingContext(ctx); err != nil {
		_ = sqlDB.Close()

		return nil, fmt.Errorf("%s: failed to ping db: %w", op, err)
	}

	return &Storage{
		DB:     db,
		logger: logger,
	}, nil
}
