package runbook

import "time"

type Runbook struct {
	ID                           int64     `json:"id"`
	IncidentID                   string    `json:"incident_id"`
	Summary                      string    `json:"summary"`
	ProbableCauses               string    `json:"probable_causes"`
	InvestigationSteps           string    `json:"investigation_steps"`
	RemediationRecommendations   string    `json:"remediation_recommendations"`
	GeneratedAt                  time.Time `json:"generated_at"`
}