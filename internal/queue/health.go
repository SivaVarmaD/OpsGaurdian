package queue

import (
	"context"

	"github.com/go-redis/redis/v8"
)

func HealthCheck(
	ctx context.Context,
	client *redis.Client,
) error {

	return client.Ping(ctx).Err()
}
