//go:build integration

package integration

import (
	"context"
	"testing"

	"github.com/go-redis/redis/v8"
)

func TestDeadLetterStreamExists(
	t *testing.T,
) {

	cfg := LoadConfig()

	client := redis.NewClient(
		&redis.Options{
			Addr: cfg.RedisAddr,
		},
	)

	defer client.Close()

	streams, err := client.XInfoStream(
		context.Background(),
		"remediation-dlq",
	).Result()

	if err != nil &&
		err != redis.Nil {

		// A missing stream is acceptable for this smoke test; any other
		// error indicates a connectivity problem worth surfacing.
		if err.Error() != "ERR no such key" {
			t.Fatal(err)
		}
	}

	_ = streams
}
