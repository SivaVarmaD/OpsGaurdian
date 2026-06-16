package approval

import "time"

type Request struct {
	ID         int64      `json:"id"`
	IncidentID string     `json:"incident_id"`
	Service    string     `json:"service"`
	Action     string     `json:"action"`
	Status     string     `json:"status"`
	Reviewer   string     `json:"reviewer"`
	Comments   string     `json:"comments"`
	Requested  time.Time  `json:"requested_at"`
	Reviewed   *time.Time `json:"reviewed_at,omitempty"`
}