package runbook

import "context"

type RepositoryInterface interface {
	Create(
		ctx context.Context,
		runbook Runbook,
	) error

	GetByIncidentID(
		ctx context.Context,
		incidentID string,
	) (Runbook, error)
}