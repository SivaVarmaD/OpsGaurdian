package remediation

import (
	"github.com/SivaVarmaD/OpsGuardian/internal/policy"
)

// PolicyAdapter bridges the policy.Evaluator (which is decoupled from the
// remediation package) to the PolicyEvaluatorInterface expected by the
// remediation Service. It converts a remediation Job into a policy.Input.
type PolicyAdapter struct {
	evaluator *policy.Evaluator
}

func NewPolicyAdapter(
	evaluator *policy.Evaluator,
) *PolicyAdapter {

	return &PolicyAdapter{
		evaluator: evaluator,
	}
}

func (a *PolicyAdapter) Evaluate(
	job Job,
) policy.Decision {

	return a.evaluator.Evaluate(
		policy.Input{
			Service:  job.Service,
			Severity: job.Severity,
			Action:   job.Action,
		},
	)
}

var _ PolicyEvaluatorInterface = (*PolicyAdapter)(nil)
