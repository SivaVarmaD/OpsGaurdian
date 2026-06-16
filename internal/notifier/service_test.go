package notifier

import (
	"context"
	"testing"
)

type mockNotifier struct {
	called bool
}

func (m *mockNotifier) Send(
	ctx context.Context,
	n Notification,
) error {

	m.called = true

	return nil
}

func TestNotificationService(
	t *testing.T,
) {

	mock := &mockNotifier{}

	service := NewService(mock)

	service.Notify(
		context.Background(),
		Notification{
			Title: "Test",
		},
	)

	if !mock.called {

		t.Fatal(
			"expected notifier to be called",
		)
	}
}