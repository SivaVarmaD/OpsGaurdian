package queue

// Stream names used across the queue package. These are the canonical Redis
// Stream keys for the remediation pipeline.
const (
	RemediationStream = "remediation-jobs"
	RetryStream       = "remediation-retry"
	DeadLetterStream  = "remediation-dlq"
)
