package database

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

type Migrator struct {
	db *Postgres
}

func NewMigrator(
	db *Postgres,
) *Migrator {

	return &Migrator{
		db: db,
	}
}

func (m *Migrator) Run(
	ctx context.Context,
	migrationsDir string,
) error {

	files, err := os.ReadDir(
		migrationsDir,
	)

	if err != nil {
		return err
	}

	var migrationFiles []string

	for _, file := range files {

		if filepath.Ext(file.Name()) == ".sql" {

			migrationFiles = append(
				migrationFiles,
				file.Name(),
			)
		}
	}

	sort.Strings(
		migrationFiles,
	)

	for _, migration := range migrationFiles {

		applied, err :=
			m.db.MigrationApplied(
				ctx,
				migration,
			)

		if err != nil {
			return err
		}

		if applied {
			continue
		}

		content, err :=
			os.ReadFile(
				filepath.Join(
					migrationsDir,
					migration,
				),
			)

		if err != nil {
			return err
		}

		_, err = m.db.Pool.Exec(
			ctx,
			string(content),
		)

		if err != nil {

			return fmt.Errorf(
				"migration %s failed: %w",
				migration,
				err,
			)
		}

		err = m.db.MarkMigrationApplied(
			ctx,
			migration,
		)

		if err != nil {
			return err
		}
	}

	return nil
}
