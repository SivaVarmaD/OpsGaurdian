package remediation

import "context"

type AuditRepositoryInterface interface {
	Create(
		ctx context.Context,
		record AuditRecord,
	) error
}