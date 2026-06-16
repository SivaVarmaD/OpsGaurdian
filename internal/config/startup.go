package config

import "fmt"

func ValidateStartup(
	cfg Config,
) error {

	if err := Validate(
		cfg,
	); err != nil {

		return err
	}

	if cfg.DatabaseURL == "" {

		return fmt.Errorf(
			"database url missing",
		)
	}

	if cfg.RedisHost == "" {

		return fmt.Errorf(
			"redis host missing",
		)
	}

	return nil
}
