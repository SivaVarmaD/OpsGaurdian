package queue

import (
	"context"

	"github.com/go-redis/redis/v8"
)

func PublishJob(
	ctx context.Context,
	client *redis.Client,
	event RemediationEvent,
) error {

	if err := ValidateEvent(
		event,
	); err != nil {

		return err
	}

	payload, err := EncodeEvent(
		event,
	)

	if err != nil {
		return err
	}

	return client.XAdd(
		ctx,
		&redis.XAddArgs{
			Stream: RemediationStream,
			Values: map[string]interface{}{
				"payload": payload,
			},
		},
	).Err()
}
