package app

import (
	"github.com/SivaVarmaD/OpsGuardian/internal/approval"
	"github.com/SivaVarmaD/OpsGuardian/internal/database"
	"github.com/SivaVarmaD/OpsGuardian/internal/notifier"
	"github.com/SivaVarmaD/OpsGuardian/internal/policy"
	"github.com/SivaVarmaD/OpsGuardian/internal/remediation"
	"github.com/go-redis/redis/v8"
)

// WorkerContainer is the single canonical wiring point for the remediation
// worker process. It assembles the remediation Service from its concrete
// collaborators and exposes the ready-to-run Worker.
type WorkerContainer struct {
	Worker *remediation.Worker
}

func NewWorkerContainer(
	db *database.Postgres,
	redisClient *redis.Client,
	notificationService *notifier.Service,
) *WorkerContainer {

	auditRepo := remediation.NewAuditRepository(
		db,
	)

	notificationManager := remediation.NewNotificationManager(
		notificationService,
	)

	evaluator := policy.NewEvaluator(
		policy.LoadPolicy(),
	)

	policyAdapter := remediation.NewPolicyAdapter(
		evaluator,
	)

	executor := remediation.NewExecutor()

	approvalRepo := approval.NewRepository(
		db,
	)

	approvalService := approval.NewService(
		approvalRepo,
	)

	retryHandler := remediation.NewRetryHandler(
		redisClient,
	)

	service := remediation.NewService(
		executor,
		auditRepo,
		retryHandler,
		notificationManager,
		policyAdapter,
		approvalService,
	)

	worker := remediation.NewWorker(
		redisClient,
		service,
	)

	return &WorkerContainer{
		Worker: worker,
	}
}

var _ approval.RepositoryInterface = (*approval.Repository)(nil)
