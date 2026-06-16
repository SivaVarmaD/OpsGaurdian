package database

import (
	"context"

	"github.com/SivaVarmaD/OpsGuardian/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Postgres struct {
	Pool *pgxpool.Pool
}

func NewPostgres(
	ctx context.Context,
	cfg config.Config,
) (*Postgres, error) {

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)

	if err != nil {
		return nil, err
	}

	if err := pool.Ping(ctx); err != nil {
		return nil, err
	}

	return &Postgres{
		Pool: pool,
	}, nil
}

func (p *Postgres) Close() {
	p.Pool.Close()
}