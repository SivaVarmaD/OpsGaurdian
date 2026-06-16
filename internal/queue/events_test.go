package queue

import (
	"testing"
	"time"
)

func TestEventEncoding(
	t *testing.T,
) {

	event := RemediationEvent{
		IncidentID: "1",
		Service:    "payments",
		Severity:   "critical",
		Action:     "restart",
		Attempt:    1,
		CreatedAt:  time.Now(),
	}

	payload, err := EncodeEvent(
		event,
	)

	if err != nil {

		t.Fatal(err)
	}

	decoded, err := DecodeEvent(
		payload,
	)

	if err != nil {

		t.Fatal(err)
	}

	if decoded.Service != event.Service {

		t.Fatal(
			"event mismatch",
		)
	}
}
