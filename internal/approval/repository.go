package approval

import (
	"context"
	"time"

	"github.com/SivaVarmaD/OpsGuardian/internal/database"
)

type Repository struct {
	db *database.Postgres
}

func NewRepository(db *database.Postgres) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(
	ctx context.Context,
	req Request,
) error {

	_, err := r.db.Pool.Exec(
		ctx,
		`
		INSERT INTO remediation_approvals(
			incident_id,
			service_name,
			action,
			status
		)
		VALUES($1,$2,$3,'pending')
		`,
		req.IncidentID,
		req.Service,
		req.Action,
	)

	return err
}

func (r *Repository) UpdateStatus(
	ctx context.Context,
	id int64,
	status string,
	reviewer string,
	comments string,
) error {

	now := time.Now()

	_, err := r.db.Pool.Exec(
		ctx,
		`
		UPDATE remediation_approvals
		SET status=$1,
		    reviewer=$2,
		    comments=$3,
		    reviewed_at=$4
		WHERE id=$5
		`,
		status,
		reviewer,
		comments,
		now,
		id,
	)

	return err
}