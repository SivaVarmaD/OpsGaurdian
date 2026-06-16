package runbook

import (
	"context"
	"strings"

	"github.com/SivaVarmaD/OpsGuardian/internal/ai"
	"github.com/SivaVarmaD/OpsGuardian/internal/incidents"
)

type Service struct {
	repo     RepositoryInterface
	provider ai.Provider
}

func NewService(
	repo RepositoryInterface,
	provider ai.Provider,
) *Service {

	return &Service{
		repo:     repo,
		provider: provider,
	}
}

func (s *Service) GetByIncidentID(
	ctx context.Context,
	incidentID string,
) (Runbook, error) {

	return s.repo.GetByIncidentID(
		ctx,
		incidentID,
	)
}

func (s *Service) Generate(
	ctx context.Context,
	incident incidents.Incident,
) error {

	prompt := buildPrompt(
		incident,
	)

	content, err := s.provider.
		GenerateRunbook(
			ctx,
			prompt,
		)

	if err != nil {
		return err
	}

	return s.repo.Create(
		ctx,
		Runbook{
			IncidentID:                 incident.ID,
			Summary:                    content,
			ProbableCauses:             "AI-generated",
			InvestigationSteps:         "AI-generated",
			RemediationRecommendations: "AI-generated",
		},
	)
}

func buildPrompt(
	incident incidents.Incident,
) string {

	var builder strings.Builder

	builder.WriteString(
		"Generate an SRE runbook.\n",
	)

	builder.WriteString(
		"Incident Title: " +
			incident.Title + "\n",
	)

	builder.WriteString(
		"Severity: " +
			incident.Severity + "\n",
	)

	builder.WriteString(
		"Service: " +
			incident.ServiceName + "\n",
	)

	builder.WriteString(
		"Description: " +
			incident.Description,
	)

	return builder.String()
}
