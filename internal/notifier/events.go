package notifier

type EventType string

const (
	IncidentCreated EventType = "incident_created"

	RemediationSucceeded EventType =
		"remediation_succeeded"

	RemediationFailed EventType =
		"remediation_failed"

	ApprovalPending EventType =
		"approval_pending"

	DeadLetterGenerated EventType =
		"dead_letter_generated"
)