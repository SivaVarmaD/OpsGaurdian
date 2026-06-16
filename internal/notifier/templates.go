package notifier

import "fmt"

// RenderNotification formats a notification message based on its event type.
// It is the single entry point used by every channel (Slack, email, ...).
func RenderNotification(
	notification Notification,
) string {

	switch notification.EventType {

	case RemediationSucceeded:
		return RemediationSucceededTemplate(notification)

	case RemediationFailed:
		return RemediationFailedTemplate(notification)

	case DeadLetterGenerated:
		return DeadLetterTemplate(notification)

	default:
		return IncidentCreatedTemplate(notification)
	}
}

func IncidentCreatedTemplate(
	notification Notification,
) string {

	return fmt.Sprintf(
		`🚨 Incident Created

Incident ID: %s
Service: %s
Severity: %s

%s`,
		notification.IncidentID,
		notification.ServiceName,
		notification.Severity,
		notification.Message,
	)
}

func RemediationFailedTemplate(
	notification Notification,
) string {

	return fmt.Sprintf(
		`❌ Remediation Failed

Incident ID: %s
Service: %s
Severity: %s

%s`,
		notification.IncidentID,
		notification.ServiceName,
		notification.Severity,
		notification.Message,
	)
}

func RemediationSucceededTemplate(
	notification Notification,
) string {

	return fmt.Sprintf(
		`✅ Remediation Successful

Incident ID: %s
Service: %s
Severity: %s

%s`,
		notification.IncidentID,
		notification.ServiceName,
		notification.Severity,
		notification.Message,
	)
}

func DeadLetterTemplate(
	notification Notification,
) string {

	return fmt.Sprintf(
		`⚠ Dead Letter Queue Entry

Incident ID: %s
Service: %s
Severity: %s

%s`,
		notification.IncidentID,
		notification.ServiceName,
		notification.Severity,
		notification.Message,
	)
}
