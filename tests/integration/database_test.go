//go:build integration

package integration

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestDatabaseConnectivity(
	t *testing.T,
) {

	cfg := LoadConfig()

	pool, err := pgxpool.New(
		context.Background(),
		cfg.DatabaseURL,
	)

	if err != nil {
		t.Fatal(err)
	}

	defer pool.Close()

	err = pool.Ping(
		context.Background(),
	)

	if err != nil {

		t.Fatalf(
			"database ping failed: %v",
			err,
		)
	}
}
