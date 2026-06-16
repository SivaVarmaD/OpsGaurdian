package notifier

import "context"

type ServiceInterface interface {
	Notify(
		ctx context.Context,
		notification Notification,
	)
}

var _ ServiceInterface = (*Service)(nil)
