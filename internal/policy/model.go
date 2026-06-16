package policy

type Policy struct {
	Name string `json:"name"`

	Enabled bool `json:"enabled"`

	AllowedServices []string `json:"allowed_services"`

	BlockedServices []string `json:"blocked_services"`

	AllowedSeverities []string `json:"allowed_severities"`

	RequireApproval bool `json:"require_approval"`

	MaintenanceMode bool `json:"maintenance_mode"`
}