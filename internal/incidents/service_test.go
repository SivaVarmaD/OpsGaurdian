package incidents

import (
	"context"
	"testing"
)

type mockRepository struct {
	incident Incident
}

func (m *mockRepository) Create(
	ctx context.Context,
	incident Incident,
) error {

	m.incident = incident

	return nil
}

func (m *mockRepository) GetByID(
	ctx context.Context,
	id string,
) (Incident, error) {

	return m.incident, nil
}

func (m *mockRepository) List(
	ctx context.Context,
) ([]Incident, error) {

	return []Incident{
		m.incident,
	}, nil
}

func (m *mockRepository) ExistsOpenIncident(
	ctx context.Context,
	service string,
	title string,
) (bool, error) {

	return false, nil
}

func (m *mockRepository) GenerateTitle(
	alertName string,
	service string,
) string {

	return alertName + " on " + service
}

type mockNotifier struct{}

func (m *mockNotifier) NotifyIncidentCreated(
	ctx context.Context,
	incident Incident,
) {
}

func TestIncidentServiceCreate(
	t *testing.T,
) {

	repo := &mockRepository{}

	service := NewService(
		repo,
		&mockNotifier{},
	)

	created, err := service.Create(
		context.Background(),
		Incident{
			Title: "Test",
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	if repo.incident.Title != "Test" {
		t.Fatal(
			"incident not persisted",
		)
	}

	if created.ID == "" {
		t.Fatal(
			"expected a generated incident ID",
		)
	}
}
