package incidents

import "time"

type Incident struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Severity    string    `json:"severity"`
	Status      string    `json:"status"`
	ServiceName string    `json:"service_name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}