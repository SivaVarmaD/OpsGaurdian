package approval

import (
	"context"

	"github.com/SivaVarmaD/OpsGuardian/internal/remediation"
)

type Service struct {
	repo RepositoryInterface
}

func NewService(
	repo RepositoryInterface,
) *Service {

	return &Service{
		repo: repo,
	}
}

func (s *Service) RequestApproval(
	ctx context.Context,
	job remediation.Job,
) error {

	return s.repo.Create(
		ctx,
		Request{
			IncidentID: job.IncidentID,
			Service:    job.Service,
			Action:     job.Action,
		},
	)
}

func (s *Service) Approve(
	ctx context.Context,
	id int64,
	reviewer string,
	comments string,
) error {

	return s.repo.UpdateStatus(
		ctx,
		id,
		"approved",
		reviewer,
		comments,
	)
}

func (s *Service) Reject(
	ctx context.Context,
	id int64,
	reviewer string,
	comments string,
) error {

	return s.repo.UpdateStatus(
		ctx,
		id,
		"rejected",
		reviewer,
		comments,
	)
}

var _ remediation.ApprovalServiceInterface = (*Service)(nil)
