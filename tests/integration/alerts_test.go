//go:build integration

package integration

import (
	"bytes"
	"net/http"
	"testing"
)

func TestAlertmanagerWebhook(
	t *testing.T,
) {

	payload := []byte(`
{
  "receiver":"default",
  "status":"firing",
  "alerts":[
    {
      "status":"firing",
      "labels":{
        "alertname":"PodCrashLooping",
        "service":"payments",
        "severity":"critical"
      }
    }
  ]
}
`)

	response, err := http.Post(
		"http://localhost:8080/api/v1/alerts",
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

	if response.StatusCode != http.StatusAccepted {

		t.Fatalf(
			"expected 202 got %d",
			response.StatusCode,
		)
	}
}
