package database

import (
	"context"
)

func (p *Postgres) HealthCheck(
	ctx context.Context,
) error {

	return p.Pool.Ping(ctx)
}
