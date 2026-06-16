package queue

import (
	"context"

	"github.com/go-redis/redis/v8"
)

const (
	ConsumerGroup = "opsguardian-workers"
	ConsumerName  = "worker-1"
)

func EnsureConsumerGroup(
	ctx context.Context,
	client *redis.Client,
) error {

	err := client.XGroupCreateMkStream(
		ctx,
		RemediationStream,
		ConsumerGroup,
		"$",
	).Err()

	if err != nil &&
		err.Error() != "BUSYGROUP Consumer Group name already exists" {
		return err
	}

	return nil
}

func ReadJobs(
	ctx context.Context,
	client *redis.Client,
	count int64,
) ([]redis.XMessage, error) {

	streams, err := client.XReadGroup(
		ctx,
		&redis.XReadGroupArgs{
			Group:    ConsumerGroup,
			Consumer: ConsumerName,
			Streams:  []string{RemediationStream, ">"},
			Count:    count,
			Block:    0,
		},
	).Result()

	if err != nil {
		return nil, err
	}

	var messages []redis.XMessage

	for _, stream := range streams {
		messages = append(messages, stream.Messages...)
	}

	return messages, nil
}

func AckJob(
	ctx context.Context,
	client *redis.Client,
	messageID string,
) error {

	return client.XAck(
		ctx,
		RemediationStream,
		ConsumerGroup,
		messageID,
	).Err()
}