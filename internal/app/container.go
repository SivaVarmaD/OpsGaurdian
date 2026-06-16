package app

import (
	"github.com/SivaVarmaD/OpsGuardian/internal/ai"
	"github.com/SivaVarmaD/OpsGuardian/internal/alertmanager"
	"github.com/SivaVarmaD/OpsGuardian/internal/approval"
	"github.com/SivaVarmaD/OpsGuardian/internal/database"
	"github.com/SivaVarmaD/OpsGuardian/internal/incidents"
	"github.com/SivaVarmaD/OpsGuardian/internal/notifier"
	"github.com/SivaVarmaD/OpsGuardian/internal/remediation"
	"github.com/SivaVarmaD/OpsGuardian/internal/runbook"

	"github.com/go-redis/redis/v8"
)

// Container holds the fully constructed API handlers and shared dependencies.
// It is the single canonical wiring point for the API process.
type Container struct {
	IncidentHandler *incidents.Handler
	AlertHandler    *alertmanager.Handler
	RunbookHandler  *runbook.Handler
	ApprovalHandler *approval.Handler

	AuditRepository *remediation.AuditRepository

	DB    *database.Postgres
	Redis *redis.Client
}

// Dependencies are the externally created collaborators the container needs.
type Dependencies struct {
	DB                  *database.Postgres
	Redis               *redis.Client
	NotificationService *notifier.Service
	RunbookProvider     ai.Provider
}

func NewContainer(
	deps Dependencies,
) *Container {

	incidentRepo := incidents.NewRepository(
		deps.DB,
	)

	incidentService := incidents.NewService(
		incidentRepo,
		deps.NotificationService,
	)

	incidentHandler := incidents.NewHandler(
		incidentService,
	)

	alertService := alertmanager.NewService(
		incidentRepo,
		deps.Redis,
	)

	alertHandler := alertmanager.NewHandler(
		alertService,
	)

	runbookRepo := runbook.NewRepository(
		deps.DB,
	)

	runbookService := runbook.NewService(
		runbookRepo,
		deps.RunbookProvider,
	)

	runbookHandler := runbook.NewHandler(
		runbookService,
	)

	approvalRepo := approval.NewRepository(
		deps.DB,
	)

	approvalService := approval.NewService(
		approvalRepo,
	)

	approvalHandler := approval.NewHandler(
		approvalService,
	)

	auditRepo := remediation.NewAuditRepository(
		deps.DB,
	)

	return &Container{
		IncidentHandler: incidentHandler,
		AlertHandler:    alertHandler,
		RunbookHandler:  runbookHandler,
		ApprovalHandler: approvalHandler,
		AuditRepository: auditRepo,
		DB:              deps.DB,
		Redis:           deps.Redis,
	}
}
