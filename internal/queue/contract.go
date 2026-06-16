package queue

import "fmt"

func ValidateEvent(
	event RemediationEvent,
) error {

	if event.Service == "" {

		return fmt.Errorf(
			"service required",
		)
	}

	if event.Action == "" {

		return fmt.Errorf(
			"action required",
		)
	}

	if event.Severity == "" {

		return fmt.Errorf(
			"severity required",
		)
	}

	return nil
}
