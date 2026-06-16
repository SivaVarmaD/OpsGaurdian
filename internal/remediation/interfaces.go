package remediation

import (
	"context"

	"github.com/SivaVarmaD/OpsGuardian/internal/policy"
)

type RetryHandlerInterface interface {
	HandleFailure(
		ctx context.Context,
		messageID string,
		job Job,
		err error,
	) error
}

type NotificationManagerInterface interface {
	NotifySuccess(
		ctx context.Context,
		job Job,
	)

	NotifyFailure(
		ctx context.Context,
		job Job,
		err error,
	)
}

type PolicyEvaluatorInterface interface {
	Evaluate(
		job Job,
	) policy.Decision
}

type ApprovalServiceInterface interface {
	RequestApproval(
		ctx context.Context,
		job Job,
	) error
}
