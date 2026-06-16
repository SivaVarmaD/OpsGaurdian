package remediation

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/SivaVarmaD/OpsGuardian/internal/queue"
	"github.com/go-redis/redis/v8"
)

// Worker consumes remediation events from Redis Streams and delegates each one
// to the remediation Service. It is intentionally thin: decode, hand off, ack.
type Worker struct {
	redis   *redis.Client
	service *Service
}

func NewWorker(
	redisClient *redis.Client,
	service *Service,
) *Worker {

	return &Worker{
		redis:   redisClient,
		service: service,
	}
}

func (w *Worker) Start(
	ctx context.Context,
) error {

	if err := queue.EnsureConsumerGroup(
		ctx,
		w.redis,
	); err != nil {

		return err
	}

	for {

		if ctx.Err() != nil {
			return ctx.Err()
		}

		messages, err := queue.ReadJobs(
			ctx,
			w.redis,
			10,
		)

		if err != nil {

			if ctx.Err() != nil {
				return ctx.Err()
			}

			log.Printf(
				"failed reading jobs: %v",
				err,
			)

			time.Sleep(2 * time.Second)

			continue
		}

		for _, msg := range messages {

			payload, ok := msg.Values["payload"].(string)

			if !ok {

				log.Printf(
					"message %s missing payload",
					msg.ID,
				)

				_ = queue.AckJob(ctx, w.redis, msg.ID)

				continue
			}

			event, err := queue.DecodeEvent(payload)

			if err != nil {

				log.Printf(
					"event decode failed: %v",
					err,
				)

				continue
			}

			job := Job{
				IncidentID: event.IncidentID,
				Service:    event.Service,
				Severity:   event.Severity,
				Action:     event.Action,
			}

			if err := w.service.Process(
				ctx,
				job,
				msg.ID,
			); err != nil {

				log.Printf(
					"job processing failed: %v",
					fmt.Errorf("%s: %w", job.Service, err),
				)

				continue
			}

			_ = queue.AckJob(
				ctx,
				w.redis,
				msg.ID,
			)
		}
	}
}
