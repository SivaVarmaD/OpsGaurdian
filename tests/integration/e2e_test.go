//go:build integration

package integration

import (
	"bytes"
	"net/http"
	"testing"
)

func TestIncidentLifecycle(
	t *testing.T,
) {

	payload := []byte(`
{
	"title":"Pod CrashLoop",
	"severity":"critical",
	"service_name":"payments",
	"description":"pod repeatedly restarting"
}
`)

	resp, err := http.Post(
		"http://localhost:8080/api/v1/incidents",
		"application/json",
		bytes.NewBuffer(payload),
	)

	if err != nil {
		t.Fatal(err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {

		t.Fatalf(
			"expected 201 got %d",
			resp.StatusCode,
		)
	}
}
