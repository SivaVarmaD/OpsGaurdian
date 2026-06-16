package policy

import (
	"testing"
)

func TestBlockedService(
	t *testing.T,
) {

	evaluator := NewEvaluator(
		Policy{
			Enabled: true,

			BlockedServices: []string{
				"payments",
			},

			AllowedSeverities: []string{
				"critical",
			},
		},
	)

	decision := evaluator.Evaluate(
		Input{
			Service:  "payments",
			Severity: "critical",
		},
	)

	if decision.Allowed {

		t.Fatal(
			"expected service to be blocked",
		)
	}
}
