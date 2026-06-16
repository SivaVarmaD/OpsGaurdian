package remediation

import (
	"fmt"
)

func ValidateJob(
	job Job,
) error {

	if job.Service == "" {

		return fmt.Errorf(
			"service required",
		)
	}

	if job.Action == "" {

		return fmt.Errorf(
			"action required",
		)
	}

	return nil
}
