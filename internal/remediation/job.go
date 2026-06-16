package remediation

import "time"

type Job struct {
	IncidentID string    `json:"incident_id"`
	Service    string    `json:"service"`
	Severity   string    `json:"severity"`
	Action     string    `json:"action"`
	CreatedAt  time.Time `json:"created_at"`
}