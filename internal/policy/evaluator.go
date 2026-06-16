package policy

import (
	"strings"
)

// Input is the policy-evaluation request. It is intentionally decoupled from
// the remediation package so that policy does not import remediation, which
// keeps the package import graph acyclic.
type Input struct {
	Service  string
	Severity string
	Action   string
}

type Evaluator struct {
	policy Policy
}

func NewEvaluator(
	p Policy,
) *Evaluator {

	return &Evaluator{
		policy: p,
	}
}

func (e *Evaluator) Evaluate(
	input Input,
) Decision {

	if !e.policy.Enabled {

		return Decision{
			Allowed: false,
			Reason:  "policy disabled",
		}
	}

	if e.policy.MaintenanceMode {

		return Decision{
			Allowed: false,
			Reason:  "maintenance window active",
		}
	}

	for _, blocked := range e.policy.BlockedServices {

		if strings.EqualFold(
			blocked,
			input.Service,
		) {

			return Decision{
				Allowed: false,
				Reason:  "service blocked",
			}
		}
	}

	if len(e.policy.AllowedServices) > 0 {

		found := false

		for _, allowed := range e.policy.AllowedServices {

			if strings.EqualFold(
				allowed,
				input.Service,
			) {

				found = true
				break
			}
		}

		if !found {

			return Decision{
				Allowed: false,
				Reason:  "service not allowlisted",
			}
		}
	}

	severityAllowed := false

	for _, severity := range e.policy.AllowedSeverities {

		if strings.EqualFold(
			severity,
			input.Severity,
		) {

			severityAllowed = true
			break
		}
	}

	if !severityAllowed {

		return Decision{
			Allowed: false,
			Reason:  "severity not permitted",
		}
	}

	if e.policy.RequireApproval {

		return Decision{
			Allowed:         true,
			RequireApproval: true,
			Reason:          "approval required",
		}
	}

	return Decision{
		Allowed: true,
		Reason:  "approved by policy",
	}
}
