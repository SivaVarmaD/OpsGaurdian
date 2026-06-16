package database

import (
	"context"
)

func (p *Postgres) MigrationApplied(
	ctx context.Context,
	version string,
) (bool, error) {

	var count int

	err := p.Pool.QueryRow(
		ctx,
		`
		SELECT COUNT(*)
		FROM schema_migrations
		WHERE version = $1
		`,
		version,
	).Scan(&count)

	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func (p *Postgres) MarkMigrationApplied(
	ctx context.Context,
	version string,
) error {

	_, err := p.Pool.Exec(
		ctx,
		`
		INSERT INTO schema_migrations(version)
		VALUES($1)
		`,
		version,
	)

	return err
}