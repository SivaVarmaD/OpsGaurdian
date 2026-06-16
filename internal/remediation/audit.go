package remediation

import (
	"context"
	"time"

	"github.com/SivaVarmaD/OpsGuardian/internal/database"
)

type AuditRecord struct {
	IncidentID string    `json:"incident_id"`
	Service    string    `json:"service"`
	Action     string    `json:"action"`
	Status     string    `json:"status"`
	Message    string    `json:"message"`
	CreatedAt  time.Time `json:"created_at"`
}

type AuditRepository struct {
	db *database.Postgres
}

func NewAuditRepository(
	db *database.Postgres,
) *AuditRepository {

	return &AuditRepository{
		db: db,
	}
}

func (r *AuditRepository) Create(
	ctx context.Context,
	record AuditRecord,
) error {

	if record.CreatedAt.IsZero() {
		record.CreatedAt = time.Now()
	}

	query := `
	INSERT INTO remediation_audit (
		incident_id,
		service_name,
		action,
		status,
		message,
		created_at
	)
	VALUES ($1,$2,$3,$4,$5,$6)
	`

	_, err := r.db.Pool.Exec(
		ctx,
		query,
		record.IncidentID,
		record.Service,
		record.Action,
		record.Status,
		record.Message,
		record.CreatedAt,
	)

	return err
}

// List returns the most recent remediation audit records, newest first.
func (r *AuditRepository) List(
	ctx context.Context,
	limit int,
) ([]AuditRecord, error) {

	if limit <= 0 {
		limit = 50
	}

	rows, err := r.db.Pool.Query(
		ctx,
		`
		SELECT
			incident_id,
			service_name,
			action,
			status,
			message,
			created_at
		FROM remediation_audit
		ORDER BY created_at DESC
		LIMIT $1
		`,
		limit,
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	records := []AuditRecord{}

	for rows.Next() {

		var record AuditRecord

		if err := rows.Scan(
			&record.IncidentID,
			&record.Service,
			&record.Action,
			&record.Status,
			&record.Message,
			&record.CreatedAt,
		); err != nil {
			return nil, err
		}

		records = append(records, record)
	}

	return records, nil
}
