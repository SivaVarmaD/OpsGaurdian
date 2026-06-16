package notifier

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
)

type SlackNotifier struct {
	webhookURL string
}

type slackPayload struct {
	Text string `json:"text"`
}

func NewSlackNotifier(
	webhookURL string,
) *SlackNotifier {

	return &SlackNotifier{
		webhookURL: webhookURL,
	}
}

func (s *SlackNotifier) Send(
	ctx context.Context,
	notification Notification,
) error {

	payload := slackPayload{
		Text: RenderNotification(notification),
	}

	body, err := json.Marshal(payload)

	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		s.webhookURL,
		bytes.NewBuffer(body),
	)

	if err != nil {
		return err
	}

	req.Header.Set(
		"Content-Type",
		"application/json",
	)

	resp, err := http.DefaultClient.Do(req)

	if err != nil {
		return err
	}

	defer resp.Body.Close()

	return nil
}