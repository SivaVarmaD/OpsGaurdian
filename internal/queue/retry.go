// File: internal/queue/retry.go
package queue

import (
	"context"
	"time"

	"github.com/go-redis/redis/v8"
)

func PublishRetry(
	ctx context.Context,
	client *redis.Client,
	values map[string]interface{},
) error {

	return client.XAdd(
		ctx,
		&redis.XAddArgs{
			Stream: RetryStream,
			Values: values,
		},
	).Err()
}

func PublishDeadLetter(
	ctx context.Context,
	client *redis.Client,
	values map[string]interface{},
) error {

	return client.XAdd(
		ctx,
		&redis.XAddArgs{
			Stream: DeadLetterStream,
			Values: values,
		},
	).Err()
}

func StoreRetryAttempt(
	ctx context.Context,
	client *redis.Client,
	key string,
	attempt int,
	ttl time.Duration,
) error {

	return client.Set(
		ctx,
		key,
		attempt,
		ttl,
	).Err()
}

func GetRetryAttempt(
	ctx context.Context,
	client *redis.Client,
	key string,
) (int, error) {

	value, err := client.Get(ctx, key).Int()

	if err == redis.Nil {
		return 0, nil
	}

	return value, err
}