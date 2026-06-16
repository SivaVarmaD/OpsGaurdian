package queue

import (
	"encoding/json"
	"time"
)

type RemediationEvent struct {
	IncidentID string    `json:"incident_id"`
	Service    string    `json:"service"`
	Severity   string    `json:"severity"`
	Action     string    `json:"action"`
	Attempt    int       `json:"attempt"`
	CreatedAt  time.Time `json:"created_at"`
}

func EncodeEvent(
	event RemediationEvent,
) (string, error) {

	bytes, err := json.Marshal(event)

	if err != nil {
		return "", err
	}

	return string(bytes), nil
}

func DecodeEvent(
	payload string,
) (RemediationEvent, error) {

	var event RemediationEvent

	err := json.Unmarshal(
		[]byte(payload),
		&event,
	)

	return event, err
}