package notifier

import "context"

type Notification struct {
	EventType  EventType

	Title       string
	Message     string
	Severity    string
	ServiceName string
	IncidentID  string
}

type Notifier interface {
	Send(
		ctx context.Context,
		notification Notification,
	) error
}