package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

type OpenAIProvider struct {
	apiKey  string
	baseURL string
	model   string
}

func NewOpenAIProvider(
	apiKey string,
	baseURL string,
	model string,
) *OpenAIProvider {

	return &OpenAIProvider{
		apiKey:  apiKey,
		baseURL: baseURL,
		model:   model,
	}
}

type chatRequest struct {
	Model   string    `json:"model"`
	Messages []message `json:"messages"`
}

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatResponse struct {
	Choices []struct {
		Message message `json:"message"`
	} `json:"choices"`
}

func (o *OpenAIProvider) GenerateRunbook(
	ctx context.Context,
	prompt string,
) (string, error) {

	reqBody := chatRequest{
		Model: o.model,
		Messages: []message{
			{
				Role:    "system",
				Content: "You are an SRE assistant.",
			},
			{
				Role:    "user",
				Content: prompt,
			},
		},
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		o.baseURL+"/chat/completions",
		bytes.NewBuffer(body),
	)

	if err != nil {
		return "", err
	}

	req.Header.Set(
		"Authorization",
		"Bearer "+o.apiKey,
	)

	req.Header.Set(
		"Content-Type",
		"application/json",
	)

	resp, err := http.DefaultClient.Do(req)

	if err != nil {
		return "", err
	}

	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return "", fmt.Errorf(
			"llm request failed: %d",
			resp.StatusCode,
		)
	}

	var result chatResponse

	err = json.NewDecoder(resp.Body).
		Decode(&result)

	if err != nil {
		return "", err
	}

	if len(result.Choices) == 0 {
		return "", fmt.Errorf(
			"no completion returned",
		)
	}

	return result.Choices[0].
		Message.Content, nil
}