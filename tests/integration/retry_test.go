//go:build integration

package integration

import (
	"testing"
	"time"

	"github.com/SivaVarmaD/OpsGuardian/internal/remediation"
)

func TestBackoffCalculation(
	t *testing.T,
) {

	tests := []struct {
		attempt  int
		expected time.Duration
	}{
		{1, 5 * time.Second},
		{2, 10 * time.Second},
		{3, 20 * time.Second},
	}

	for _, tc := range tests {

		result :=
			remediation.CalculateBackoff(
				tc.attempt,
			)

		if result != tc.expected {

			t.Fatalf(
				"attempt %d expected %v got %v",
				tc.attempt,
				tc.expected,
				result,
			)
		}
	}
}
