package postgres

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"

	"user-service/pkg/modules"
)

type DB struct {
	SQLX *sqlx.DB
}

func Connect(ctx context.Context, cfg modules.PostgreConfig) (*DB, error) {
	db, err := sqlx.ConnectContext(ctx, "postgres", cfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("connect postgres: %w", err)
	}

	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	return &DB{SQLX: db}, nil
}

func (d *DB) Close() error {
	if d == nil || d.SQLX == nil {
		return nil
	}
	return d.SQLX.Close()
}

func AutoMigrate(cfg modules.PostgreConfig, migrationsDir string) error {
	abs, err := filepath.Abs(migrationsDir)
	if err != nil {
		return fmt.Errorf("resolve migrations path: %w", err)
	}

	source := "file://" + abs
	m, err := migrate.New(source, "postgres://"+dsnToURLQuery(cfg))
	if err != nil {
		return fmt.Errorf("create migrate instance: %w", err)
	}
	defer func() { _, _ = m.Close() }()

	if err := m.Up(); err != nil {
		if errors.Is(err, migrate.ErrNoChange) {
			return nil
		}
		return fmt.Errorf("run up migrations: %w", err)
	}

	return nil
}

func dsnToURLQuery(cfg modules.PostgreConfig) string {
	return fmt.Sprintf(
		"%s:%s@%s:%s/%s?sslmode=%s",
		cfg.User,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.DBName,
		cfg.SSLMode,
	)
}
