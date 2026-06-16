package incidents

import "context"

type RepositoryInterface interface {
	Create(ctx context.Context, incident Incident) error

	GetByID(
		ctx context.Context,
		id string,
	) (Incident, error)

	List(
		ctx context.Context,
	) ([]Incident, error)

	ExistsOpenIncident(
		ctx context.Context,
		service string,
		title string,
	) (bool, error)

	GenerateTitle(
		alertName string,
		service string,
	) string
}