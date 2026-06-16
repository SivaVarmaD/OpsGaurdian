//go:build integration

package integration

import (
	"bytes"
	"net/http"
	"testing"
)

func TestCreateIncidentEndpoint(
	t *testing.T,
) {

	payload := []byte(`
{
  "title":"CPU Spike",
  "severity":"critical",
  "service_name":"payments",
  "description":"CPU usage exceeded threshold"
}
`)

	response, err := http.Post(
		"http://localhost:8080/api/v1/incidents",
		"application/json",
		bytes.NewBuffer(payload),
	)

	if err != nil {

		t.Fatalf(
			"request failed: %v",
			err,
		)
	}

	defer response.Body.Close()

	if response.StatusCode != http.StatusCreated {

		t.Fatalf(
			"expected 201 got %d",
			response.StatusCode,
		)
	}
}
