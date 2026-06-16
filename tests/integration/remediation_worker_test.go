//go:build integration

package integration

import (
	"context"
	"testing"
	"time"

	"github.com/SivaVarmaD/OpsGuardian/internal/queue"
	"github.com/go-redis/redis/v8"
)

func TestRemediationEventPublishing(
	t *testing.T,
) {

	cfg := LoadConfig()

	client := redis.NewClient(
		&redis.Options{
			Addr: cfg.RedisAddr,
		},
	)

	defer client.Close()

	event := queue.RemediationEvent{
		IncidentID: "incident-123",
		Service:    "payments",
		Severity:   "critical",
		Action:     "restart_deployment",
		Attempt:    1,
		CreatedAt:  time.Now(),
	}

	err := queue.PublishJob(
		context.Background(),
		client,
		event,
	)

	if err != nil {
		t.Fatal(err)
	}
}
