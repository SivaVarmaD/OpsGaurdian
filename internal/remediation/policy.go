// File: internal/remediation/policy.go
package remediation

func ShouldRetry(
	job Job,
	err error,
) bool {

	if err == nil {
		return false
	}

	switch job.Action {

	case ActionRestartDeployment,
		ActionScaleDeployment:

		return true

	default:

		return false
	}
}