//go:build integration

package integration

import (
	"context"
	"testing"

	"github.com/go-redis/redis/v8"
)

func TestRedisConnectivity(
	t *testing.T,
) {

	cfg := LoadConfig()

	client := redis.NewClient(
		&redis.Options{
			Addr: cfg.RedisAddr,
		},
	)

	defer client.Close()

	err := client.Ping(
		context.Background(),
	).Err()

	if err != nil {

		t.Fatalf(
			"redis ping failed: %v",
			err,
		)
	}
}
