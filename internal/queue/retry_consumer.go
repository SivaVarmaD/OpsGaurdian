// File: internal/queue/retry_consumer.go
package queue

import (
	"context"

	"github.com/go-redis/redis/v8"
)

func ReadRetryJobs(
	ctx context.Context,
	client *redis.Client,
	count int64,
) ([]redis.XMessage, error) {

	streams, err := client.XRead(
		ctx,
		&redis.XReadArgs{
			Streams: []string{
				RetryStream,
				"0",
			},
			Count: count,
			Block: 0,
		},
	).Result()

	if err != nil {
		return nil, err
	}

	var messages []redis.XMessage

	for _, stream := range streams {
		messages = append(
			messages,
			stream.Messages...,
		)
	}

	return messages, nil
}