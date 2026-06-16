package alertmanager

import (
	"context"
	"time"

	"github.com/SivaVarmaD/OpsGuardian/internal/incidents"
	"github.com/SivaVarmaD/OpsGuardian/internal/queue"
	"github.com/SivaVarmaD/OpsGuardian/internal/remediation"
	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
)

type Service struct {
	repo  *incidents.Repository
	redis *redis.Client
}

func NewService(
	repo *incidents.Repository,
	redisClient *redis.Client,
) *Service {

	return &Service{
		repo:  repo,
		redis: redisClient,
	}
}

func (s *Service) Process(
	ctx context.Context,
	payload WebhookPayload,
) error {

	for _, alert := range payload.Alerts {

		service := alert.Labels["service"]
		severity := alert.Labels["severity"]
		alertName := alert.Labels["alertname"]

		title := s.repo.GenerateTitle(
			alertName,
			service,
		)

		exists, err := s.repo.ExistsOpenIncident(
			ctx,
			service,
			title,
		)

		if err != nil {
			return err
		}

		if exists {
			continue
		}

		incident := incidents.Incident{
			ID:          uuid.NewString(),
			Title:       title,
			Severity:    severity,
			Status:      "open",
			ServiceName: service,
			Description: alert.Annotations["summary"],
		}

		err = s.repo.Create(
			ctx,
			incident,
		)

		if err != nil {
			return err
		}

		job := remediation.Job{
			IncidentID: incident.ID,
			Service:    service,
			Severity:   severity,
			Action:     remediation.ActionRestartDeployment,
			CreatedAt:  time.Now(),
		}

		err = queue.PublishJob(
			ctx,
			s.redis,
			queue.RemediationEvent{
				IncidentID: job.IncidentID,
				Service:    job.Service,
				Severity:   job.Severity,
				Action:     job.Action,
				Attempt:    0,
				CreatedAt:  job.CreatedAt,
			},
		)

		if err != nil {
			return err
		}
	}

	return nil
}