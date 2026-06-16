package policy

func DefaultPolicy() Policy {

	return Policy{
		Name:    "default",
		Enabled: true,

		AllowedServices: []string{},

		BlockedServices: []string{},

		AllowedSeverities: []string{
			"critical",
			"high",
			"medium",
		},

		RequireApproval: false,

		MaintenanceMode: false,
	}
}