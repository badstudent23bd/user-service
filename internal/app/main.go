package app

import (
	"context"
	"fmt"

	"user-service/internal/database/postgres"
	"user-service/pkg/modules"
)

func RunMigrationCheck(ctx context.Context, cfg modules.PostgreConfig) error {
	if err := postgres.AutoMigrate(cfg, "database/migrations"); err != nil {
		return fmt.Errorf("auto migrate: %w", err)
	}

	db, err := postgres.Connect(ctx, cfg)
	if err != nil {
		return err
	}
	defer db.Close()

	var exists bool
	if err := db.SQLX.GetContext(ctx, &exists, `SELECT EXISTS (
		SELECT 1
		FROM information_schema.tables
		WHERE table_schema = 'public' AND table_name = 'users'
	)`); err != nil {
		return fmt.Errorf("check users table exists: %w", err)
	}
	if !exists {
		return fmt.Errorf("users table does not exist after migrations")
	}

	var count int
	if err := db.SQLX.GetContext(ctx, &count, `SELECT COUNT(*) FROM users`); err != nil {
		return fmt.Errorf("count users: %w", err)
	}

	return nil
}
