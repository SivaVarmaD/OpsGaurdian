//go:build integration

package integration

import (
	"bytes"
	"net/http"
	"testing"
)

func TestApprovalEndpoint(
	t *testing.T,
) {

	payload := []byte(`
{
	"reviewer":"sre-team",
	"comments":"approved for testing"
}
`)

	req, err := http.NewRequest(
		http.MethodPost,
		"http://localhost:8080/api/v1/approvals/1/approve",
		bytes.NewBuffer(payload),
	)

	if err != nil {
		t.Fatal(err)
	}

	req.Header.Set(
		"Content-Type",
		"application/json",
	)

	client := &http.Client{}

	resp, err := client.Do(req)

	if err != nil {
		t.Fatal(err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {

		t.Fatalf(
			"expected 200 got %d",
			resp.StatusCode,
		)
	}
}
