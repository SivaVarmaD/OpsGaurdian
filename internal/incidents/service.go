package incidents

import (
	"context"

	"github.com/SivaVarmaD/OpsGuardian/internal/metrics"
	"github.com/google/uuid"
)

// NotificationPublisher is implemented by the notifier service. It is declared
// here (rather than importing the notifier package) so that incidents has no
// dependency on notifier, which keeps the import graph acyclic.
type NotificationPublisher interface {
	NotifyIncidentCreated(
		ctx context.Context,
		incident Incident,
	)
}

type Service struct {
	repo     RepositoryInterface
	notifier NotificationPublisher
}

func NewService(
	repo RepositoryInterface,
	notifier NotificationPublisher,
) *Service {

	return &Service{
		repo:     repo,
		notifier: notifier,
	}
}

// Create persists a new incident, returning the stored incident (with its
// generated ID) so callers can reference it downstream.
func (s *Service) Create(
	ctx context.Context,
	incident Incident,
) (Incident, error) {

	if incident.ID == "" {
		incident.ID = uuid.NewString()
	}

	if incident.Status == "" {
		incident.Status = "open"
	}

	if err := s.repo.Create(
		ctx,
		incident,
	); err != nil {
		return Incident{}, err
	}

	metrics.IncidentsCreated.Inc()

	if s.notifier != nil {

		s.notifier.NotifyIncidentCreated(
			ctx,
			incident,
		)
	}

	return incident, nil
}

func (s *Service) GetByID(
	ctx context.Context,
	id string,
) (Incident, error) {

	return s.repo.GetByID(
		ctx,
		id,
	)
}

func (s *Service) List(
	ctx context.Context,
) ([]Incident, error) {

	return s.repo.List(
		ctx,
	)
}
