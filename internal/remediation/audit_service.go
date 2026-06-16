package remediation

import "context"

type AuditService struct {
	repo AuditRepositoryInterface
}

func NewAuditService(
	repo AuditRepositoryInterface,
) *AuditService {

	return &AuditService{
		repo: repo,
	}
}

func (s *AuditService) Log(
	ctx context.Context,
	record AuditRecord,
) error {

	return s.repo.Create(
		ctx,
		record,
	)
}
