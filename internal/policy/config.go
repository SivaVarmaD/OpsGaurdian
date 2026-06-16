package policy

import (
	"os"
	"strings"
)

func LoadPolicy() Policy {

	p := DefaultPolicy()

	allowlist := os.Getenv(
		"POLICY_ALLOWED_SERVICES",
	)

	if allowlist != "" {

		p.AllowedServices = strings.Split(
			allowlist,
			",",
		)
	}

	blocklist := os.Getenv(
		"POLICY_BLOCKED_SERVICES",
	)

	if blocklist != "" {

		p.BlockedServices = strings.Split(
			blocklist,
			",",
		)
	}

	severities := os.Getenv(
		"POLICY_ALLOWED_SEVERITIES",
	)

	if severities != "" {

		p.AllowedSeverities = strings.Split(
			severities,
			",",
		)
	}

	if os.Getenv(
		"POLICY_REQUIRE_APPROVAL",
	) == "true" {

		p.RequireApproval = true
	}

	if os.Getenv(
		"POLICY_MAINTENANCE_MODE",
	) == "true" {

		p.MaintenanceMode = true
	}

	return p
}