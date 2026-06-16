package runbook

import (
	"context"

	"github.com/SivaVarmaD/OpsGuardian/internal/database"
)

type Repository struct {
	db *database.Postgres
}

func NewRepository(
	db *database.Postgres,
) *Repository {

	return &Repository{db: db}
}

func (r *Repository) Create(
	ctx context.Context,
	runbook Runbook,
) error {

	_, err := r.db.Pool.Exec(
		ctx,
		`
		INSERT INTO runbooks(
			incident_id,
			summary,
			probable_causes,
			investigation_steps,
			remediation_recommendations
		)
		VALUES ($1,$2,$3,$4,$5)
		`,
		runbook.IncidentID,
		runbook.Summary,
		runbook.ProbableCauses,
		runbook.InvestigationSteps,
		runbook.RemediationRecommendations,
	)

	return err
}

func (r *Repository) GetByIncidentID(
	ctx context.Context,
	incidentID string,
) (Runbook, error) {

	var rb Runbook

	err := r.db.Pool.QueryRow(
		ctx,
		`
		SELECT
			id,
			incident_id,
			summary,
			probable_causes,
			investigation_steps,
			remediation_recommendations,
			generated_at
		FROM runbooks
		WHERE incident_id = $1
		`,
		incidentID,
	).Scan(
		&rb.ID,
		&rb.IncidentID,
		&rb.Summary,
		&rb.ProbableCauses,
		&rb.InvestigationSteps,
		&rb.RemediationRecommendations,
		&rb.GeneratedAt,
	)

	return rb, err
}