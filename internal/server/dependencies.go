package server

import (
	"context"
	"net/http"

	"github.com/SivaVarmaD/OpsGuardian/internal/database"
	"github.com/SivaVarmaD/OpsGuardian/internal/queue"
	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
)

func DependencyHealth(
	db *database.Postgres,
	redisClient *redis.Client,
) gin.HandlerFunc {

	return func(c *gin.Context) {

		status := gin.H{
			"database": "up",
			"redis":    "up",
		}

		if err := db.HealthCheck(
			context.Background(),
		); err != nil {

			status["database"] = "down"

			c.JSON(
				http.StatusServiceUnavailable,
				status,
			)

			return
		}

		if err := queue.HealthCheck(
			context.Background(),
			redisClient,
		); err != nil {

			status["redis"] = "down"

			c.JSON(
				http.StatusServiceUnavailable,
				status,
			)

			return
		}

		c.JSON(
			http.StatusOK,
			status,
		)
	}
}
