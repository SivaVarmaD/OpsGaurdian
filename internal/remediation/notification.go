package remediation

import (
	"context"
	"fmt"

	"github.com/SivaVarmaD/OpsGuardian/internal/notifier"
)

type NotificationManager struct {
	service *notifier.Service
}

func NewNotificationManager(
	service *notifier.Service,
) *NotificationManager {

	return &NotificationManager{
		service: service,
	}
}

func (n *NotificationManager) NotifySuccess(
	ctx context.Context,
	job Job,
) {

	n.service.Notify(
		ctx,
		notifier.Notification{
			EventType:   notifier.RemediationSucceeded,
			Title:       "Remediation Successful",
			Message:     "Automated remediation completed successfully.",
			Severity:    job.Severity,
			ServiceName: job.Service,
			IncidentID:  job.IncidentID,
		},
	)
}

func (n *NotificationManager) NotifyFailure(
	ctx context.Context,
	job Job,
	err error,
) {

	n.service.Notify(
		ctx,
		notifier.Notification{
			EventType:   notifier.RemediationFailed,
			Title:       "Remediation Failed",
			Message:     err.Error(),
			Severity:    job.Severity,
			ServiceName: job.Service,
			IncidentID:  job.IncidentID,
		},
	)
}

func (n *NotificationManager) NotifyDeadLetter(
	ctx context.Context,
	job Job,
	attempts int,
	err error,
) {

	n.service.Notify(
		ctx,
		notifier.Notification{
			EventType: notifier.DeadLetterGenerated,
			Title:     "Dead Letter Queue Entry",
			Message: fmt.Sprintf(
				"Remediation failed after %d attempts: %v",
				attempts,
				err,
			),
			Severity:    job.Severity,
			ServiceName: job.Service,
			IncidentID:  job.IncidentID,
		},
	)
}
