package notifier

import (
	"context"

	"github.com/SivaVarmaD/OpsGuardian/internal/incidents"
)

// NotifyIncidentCreated lets the notifier Service satisfy the
// incidents.NotificationPublisher interface. The dependency points from
// notifier -> incidents (never the reverse), keeping the graph acyclic.
func (s *Service) NotifyIncidentCreated(
	ctx context.Context,
	incident incidents.Incident,
) {

	s.Notify(
		ctx,
		Notification{
			EventType:   IncidentCreated,
			Title:       incident.Title,
			Message:     incident.Description,
			Severity:    incident.Severity,
			ServiceName: incident.ServiceName,
			IncidentID:  incident.ID,
		},
	)
}

var _ incidents.NotificationPublisher = (*Service)(nil)
