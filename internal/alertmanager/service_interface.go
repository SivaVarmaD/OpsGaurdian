package alertmanager

import (
	"context"
)

type ServiceInterface interface {
	Process(
		ctx context.Context,
		payload WebhookPayload,
	) error
}

var _ ServiceInterface = (*Service)(nil)
