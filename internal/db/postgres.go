package db

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/profitinmylife/TaskFocusBackend/internal/config"
	"log/slog"
)

var Pool *pgxpool.Pool

func Init(ctx context.Context) error {
	cfg := config.Cfg.Database

	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s",
		cfg.User,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.Name,
	)

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return fmt.Errorf("pgxpool.New: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		return fmt.Errorf("db ping failed: %w", err)
	}

	slog.Info("Connected to PostgreSQL")
	Pool = pool
	return nil
}

func Close() {
	if Pool != nil {
		Pool.Close()
		slog.Info("DB pool closed")
	}
}
