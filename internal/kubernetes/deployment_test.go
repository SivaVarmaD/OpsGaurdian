package kubernetes

import "testing"

func TestClientInitialization(
	t *testing.T,
) {

	_, err := NewClient()

	if err != nil {
		t.Log(
			"Kubernetes client unavailable:",
			err,
		)
	}
}