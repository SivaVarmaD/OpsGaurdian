package ai

import "context"

type Provider interface {
	GenerateRunbook(
		ctx context.Context,
		prompt string,
	) (string, error)
}