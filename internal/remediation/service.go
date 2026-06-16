package remediation

import (
	"context"

	"github.com/SivaVarmaD/OpsGuardian/internal/metrics"
)

// Service contains the remediation business logic. The worker delegates each
// decoded job to Process, keeping the worker itself a thin orchestration layer.
type Service struct {
	executor Executor
	audit    AuditRepositoryInterface
	retry    RetryHandlerInterface
	notifier NotificationManagerInterface
	policy   PolicyEvaluatorInterface
	approval ApprovalServiceInterface
}

func NewService(
	executor Executor,
	audit AuditRepositoryInterface,
	retry RetryHandlerInterface,
	notifier NotificationManagerInterface,
	policy PolicyEvaluatorInterface,
	approval ApprovalServiceInterface,
) *Service {

	return &Service{
		executor: executor,
		audit:    audit,
		retry:    retry,
		notifier: notifier,
		policy:   policy,
		approval: approval,
	}
}

func (s *Service) Process(
	ctx context.Context,
	job Job,
	messageID string,
) error {

	if err := ValidateJob(job); err != nil {
		return err
	}

	decision := s.policy.Evaluate(job)

	if !decision.Allowed {

		return s.audit.Create(
			ctx,
			AuditRecord{
				IncidentID: job.IncidentID,
				Service:    job.Service,
				Action:     job.Action,
				Status:     "blocked",
				Message:    decision.Reason,
			},
		)
	}

	if decision.RequireApproval {

		_ = s.audit.Create(
			ctx,
			AuditRecord{
				IncidentID: job.IncidentID,
				Service:    job.Service,
				Action:     job.Action,
				Status:     "approval_pending",
				Message:    "awaiting human approval",
			},
		)

		return s.approval.RequestApproval(
			ctx,
			job,
		)
	}

	err := s.executor.Execute(
		ctx,
		job,
	)

	if err != nil {

		metrics.RemediationFailures.Inc()

		s.notifier.NotifyFailure(
			ctx,
			job,
			err,
		)

		// Transient failures are retried with backoff; permanent ones are
		// audited and acknowledged so they are not reprocessed forever.
		if ShouldRetry(job, err) {
			return s.retry.HandleFailure(
				ctx,
				messageID,
				job,
				err,
			)
		}

		return s.audit.Create(
			ctx,
			AuditRecord{
				IncidentID: job.IncidentID,
				Service:    job.Service,
				Action:     job.Action,
				Status:     "failed",
				Message:    err.Error(),
			},
		)
	}

	metrics.RemediationSuccesses.Inc()

	s.notifier.NotifySuccess(
		ctx,
		job,
	)

	return s.audit.Create(
		ctx,
		AuditRecord{
			IncidentID: job.IncidentID,
			Service:    job.Service,
			Action:     job.Action,
			Status:     "success",
			Message:    "remediation completed",
		},
	)
}
