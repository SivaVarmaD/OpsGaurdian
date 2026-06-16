// File: internal/remediation/dead_letter_repository.go
package remediation

import (
	"context"

	"github.com/SivaVarmaD/OpsGuardian/internal/database"
)

type DeadLetterRepository struct {
	db *database.Postgres
}

func NewDeadLetterRepository(
	db *database.Postgres,
) *DeadLetterRepository {

	return &DeadLetterRepository{
		db: db,
	}
}

func (r *DeadLetterRepository) Save(
	ctx context.Context,
	service string,
	action string,
	errorMessage string,
	attempts int,
) error {

	_, err := r.db.Pool.Exec(
		ctx,
		`
		INSERT INTO remediation_dead_letters (
			service_name,
			action,
			error_message,
			attempts
		)
		VALUES ($1,$2,$3,$4)
		`,
		service,
		action,
		errorMessage,
		attempts,
	)

	return err
}