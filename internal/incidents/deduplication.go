package incidents

import (
	"context"
	"fmt"
)

func (r *Repository) ExistsOpenIncident(
	ctx context.Context,
	service string,
	title string,
) (bool, error) {

	var count int

	query := `
	SELECT COUNT(*)
	FROM incidents
	WHERE service_name = $1
	AND title = $2
	AND status = 'open'
	`

	err := r.db.Pool.QueryRow(
		ctx,
		query,
		service,
		title,
	).Scan(&count)

	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func (r *Repository) GenerateTitle(
	alertName string,
	service string,
) string {

	return fmt.Sprintf(
		"%s on %s",
		alertName,
		service,
	)
}
