package config

type PolicyConfig struct {
	AllowedServices string

	BlockedServices string

	AllowedSeverities string

	RequireApproval bool

	MaintenanceMode bool
}

func LoadPolicyConfig() PolicyConfig {

	return PolicyConfig{
		AllowedServices: getEnv(
			"POLICY_ALLOWED_SERVICES",
			"",
		),

		BlockedServices: getEnv(
			"POLICY_BLOCKED_SERVICES",
			"",
		),

		AllowedSeverities: getEnv(
			"POLICY_ALLOWED_SEVERITIES",
			"critical,high,medium",
		),

		RequireApproval: getEnv(
			"POLICY_REQUIRE_APPROVAL",
			"false",
		) == "true",

		MaintenanceMode: getEnv(
			"POLICY_MAINTENANCE_MODE",
			"false",
		) == "true",
	}
}