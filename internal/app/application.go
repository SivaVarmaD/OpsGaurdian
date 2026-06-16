package app

import (
	"context"

	"github.com/SivaVarmaD/OpsGuardian/internal/database"
	"github.com/go-redis/redis/v8"
)

type Application struct {
	DB    *database.Postgres
	Redis *redis.Client
}

func NewApplication(
	db *database.Postgres,
	redisClient *redis.Client,
) *Application {

	return &Application{
		DB:    db,
		Redis: redisClient,
	}
}

func (a *Application) Shutdown(
	ctx context.Context,
) error {

	a.DB.Close()

	return a.Redis.Close()
}
