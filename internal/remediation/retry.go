package remediation

import (
	"fmt"
	"time"
)

const (
	MaxRetries  = 3
	BaseBackoff = 5 * time.Second
)

// CalculateBackoff returns an exponential backoff duration for the given
// attempt number (1-based): 5s, 10s, 20s, ...
func CalculateBackoff(attempt int) time.Duration {
	if attempt <= 0 {
		attempt = 1
	}

	return time.Duration(1<<(attempt-1)) * BaseBackoff
}

func RetryKey(messageID string) string {
	return fmt.Sprintf("retry:%s", messageID)
}
