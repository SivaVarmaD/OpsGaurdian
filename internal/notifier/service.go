package notifier

import (
	"context"
	"log"
)

type Service struct {
	notifiers []Notifier
}

func NewService(
	notifiers ...Notifier,
) *Service {

	return &Service{
		notifiers: notifiers,
	}
}

func (s *Service) Notify(
	ctx context.Context,
	notification Notification,
) {

	for _, notifier := range s.notifiers {

		if err := notifier.Send(
			ctx,
			notification,
		); err != nil {

			log.Printf(
				"notification failed: %v",
				err,
			)
		}
	}
}