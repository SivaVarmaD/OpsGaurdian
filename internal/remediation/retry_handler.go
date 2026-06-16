// File: internal/remediation/retry_handler.go
package remediation

import (
	"context"
	"time"

	"github.com/SivaVarmaD/OpsGuardian/internal/queue"
	"github.com/go-redis/redis/v8"
)

type RetryHandler struct {
	redis *redis.Client
}

func NewRetryHandler(
	redisClient *redis.Client,
) *RetryHandler {

	return &RetryHandler{
		redis: redisClient,
	}
}

func (h *RetryHandler) HandleFailure(
	ctx context.Context,
	messageID string,
	job Job,
	err error,
) error {

	key := RetryKey(messageID)

	attempt, redisErr := queue.GetRetryAttempt(
		ctx,
		h.redis,
		key,
	)

	if redisErr != nil {
		return redisErr
	}

	attempt++

	if attempt > MaxRetries {

		return queue.PublishDeadLetter(
			ctx,
			h.redis,
			map[string]interface{}{
				"incident_id": job.IncidentID,
				"service":     job.Service,
				"severity":    job.Severity,
				"action":      job.Action,
				"error":       err.Error(),
				"attempts":    attempt,
				"failed_at":   time.Now().UTC().String(),
			},
		)
	}

	backoff := CalculateBackoff(attempt)

	if err := queue.StoreRetryAttempt(
		ctx,
		h.redis,
		key,
		attempt,
		24*time.Hour,
	); err != nil {
		return err
	}

	time.Sleep(backoff)

	return queue.PublishRetry(
		ctx,
		h.redis,
		map[string]interface{}{
			"incident_id": job.IncidentID,
			"service":     job.Service,
			"severity":    job.Severity,
			"action":      job.Action,
			"attempt":     attempt,
		},
	)
}