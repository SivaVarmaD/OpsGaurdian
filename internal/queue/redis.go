package queue

import (
	"context"
	"fmt"

	"github.com/SivaVarmaD/OpsGuardian/internal/config"
	"github.com/go-redis/redis/v8"
)

func NewRedis(cfg config.Config) *redis.Client {

	client := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", cfg.RedisHost, cfg.RedisPort),
		Password: cfg.RedisPassword,
		DB:       0,
	})

	return client
}

func Publish(
	ctx context.Context,
	client *redis.Client,
	channel string,
	message string,
) error {

	return client.Publish(
		ctx,
		channel,
		message,
	).Err()
}