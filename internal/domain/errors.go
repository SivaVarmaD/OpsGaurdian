package domain

import "errors"

var (
	ErrIncidentNotFound   = errors.New("incident not found")
	ErrApprovalRequired   = errors.New("approval required")
	ErrPolicyBlocked      = errors.New("policy blocked remediation")
	ErrRunbookNotFound    = errors.New("runbook not found")
	ErrInvalidRemediation = errors.New("invalid remediation action")
)