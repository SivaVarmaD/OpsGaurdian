package incidents

import (
	"context"

	"github.com/SivaVarmaD/OpsGuardian/internal/database"
	"github.com/google/uuid"
)

type Repository struct {
	db *database.Postgres
}

func NewRepository(db *database.Postgres) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) Create(
	ctx context.Context,
	incident Incident,
) error {

	if incident.ID == "" {
		incident.ID = uuid.NewString()
	}

	query := `
	INSERT INTO incidents (
		id,
		title,
		severity,
		status,
		service_name,
		description
	)
	VALUES ($1,$2,$3,$4,$5,$6)
	`

	_, err := r.db.Pool.Exec(
		ctx,
		query,
		incident.ID,
		incident.Title,
		incident.Severity,
		incident.Status,
		incident.ServiceName,
		incident.Description,
	)

	return err
}

func (r *Repository) GetByID(
	ctx context.Context,
	id string,
) (Incident, error) {

	var incident Incident

	err := r.db.Pool.QueryRow(
		ctx,
		`
		SELECT
			id,
			title,
			severity,
			status,
			service_name,
			description,
			created_at
		FROM incidents
		WHERE id = $1
		`,
		id,
	).Scan(
		&incident.ID,
		&incident.Title,
		&incident.Severity,
		&incident.Status,
		&incident.ServiceName,
		&incident.Description,
		&incident.CreatedAt,
	)

	return incident, err
}

func (r *Repository) List(
	ctx context.Context,
) ([]Incident, error) {

	rows, err := r.db.Pool.Query(
		ctx,
		`
		SELECT
			id,
			title,
			severity,
			status,
			service_name,
			description,
			created_at
		FROM incidents
		ORDER BY created_at DESC
		`,
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var incidents []Incident

	for rows.Next() {

		var incident Incident

		err := rows.Scan(
			&incident.ID,
			&incident.Title,
			&incident.Severity,
			&incident.Status,
			&incident.ServiceName,
			&incident.Description,
			&incident.CreatedAt,
		)

		if err != nil {
			return nil, err
		}

		incidents = append(
			incidents,
			incident,
		)
	}

	return incidents, nil
}
