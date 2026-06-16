package config

import (
	"fmt"
)

func Validate(
	cfg Config,
) error {

	if cfg.DatabaseURL == "" {

		return fmt.Errorf(
			"database url required",
		)
	}

	if cfg.RedisHost == "" {

		return fmt.Errorf(
			"redis host required",
		)
	}

	if cfg.ServerPort == "" {

		return fmt.Errorf(
			"server port required",
		)
	}

	return nil
}