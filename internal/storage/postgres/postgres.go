package postgres

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/profitinmylife/TaskFocusBackend/internal/config"
	"log"
)

func NewPostgresPool(ctx context.Context) *pgxpool.Pool {
	cfg := config.Cfg.Database

	dsn := fmt.Sprintf(
		"postgresql://%s:%s@%s:%d/%s",
		cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.Name,
	)

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatalf("unable to connect to database: %v", err)
	}

	return pool
}
