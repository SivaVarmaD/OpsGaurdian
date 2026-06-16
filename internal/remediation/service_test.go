package remediation

import (
	"context"
	"testing"

	"github.com/SivaVarmaD/OpsGuardian/internal/policy"
)

type mockExecutor struct {
	called bool
}

func (m *mockExecutor) Execute(
	ctx context.Context,
	job Job,
) error {

	m.called = true

	return nil
}

type mockAudit struct {
	records []AuditRecord
}

func (m *mockAudit) Create(
	ctx context.Context,
	record AuditRecord,
) error {

	m.records = append(m.records, record)

	return nil
}

type mockRetry struct{}

func (m *mockRetry) HandleFailure(
	ctx context.Context,
	messageID string,
	job Job,
	err error,
) error {

	return nil
}

type mockNotifier struct{}

func (m *mockNotifier) NotifySuccess(
	ctx context.Context,
	job Job,
) {
}

func (m *mockNotifier) NotifyFailure(
	ctx context.Context,
	job Job,
	err error,
) {
}

type mockPolicy struct {
	decision policy.Decision
}

func (m *mockPolicy) Evaluate(
	job Job,
) policy.Decision {

	return m.decision
}

type mockApproval struct {
	requested bool
}

func (m *mockApproval) RequestApproval(
	ctx context.Context,
	job Job,
) error {

	m.requested = true

	return nil
}

func newTestService(
	decision policy.Decision,
) (*Service, *mockExecutor, *mockAudit, *mockApproval) {

	executor := &mockExecutor{}
	audit := &mockAudit{}
	approval := &mockApproval{}

	service := NewService(
		executor,
		audit,
		&mockRetry{},
		&mockNotifier{},
		&mockPolicy{decision: decision},
		approval,
	)

	return service, executor, audit, approval
}

func TestServiceProcessSuccess(
	t *testing.T,
) {

	service, executor, audit, _ := newTestService(
		policy.Decision{Allowed: true},
	)

	err := service.Process(
		context.Background(),
		Job{
			Service: "payments",
			Action:  ActionRestartDeployment,
		},
		"123",
	)

	if err != nil {
		t.Fatalf("expected success got %v", err)
	}

	if !executor.called {
		t.Fatal("expected executor to be called")
	}

	if len(audit.records) != 1 ||
		audit.records[0].Status != "success" {
		t.Fatal("expected a success audit record")
	}
}

func TestServiceProcessBlocked(
	t *testing.T,
) {

	service, executor, audit, _ := newTestService(
		policy.Decision{Allowed: false, Reason: "service blocked"},
	)

	err := service.Process(
		context.Background(),
		Job{
			Service: "payments",
			Action:  ActionRestartDeployment,
		},
		"123",
	)

	if err != nil {
		t.Fatalf("expected nil got %v", err)
	}

	if executor.called {
		t.Fatal("executor must not run for blocked jobs")
	}

	if len(audit.records) != 1 ||
		audit.records[0].Status != "blocked" {
		t.Fatal("expected a blocked audit record")
	}
}

func TestServiceProcessRequiresApproval(
	t *testing.T,
) {

	service, executor, _, approval := newTestService(
		policy.Decision{Allowed: true, RequireApproval: true},
	)

	err := service.Process(
		context.Background(),
		Job{
			Service: "payments",
			Action:  ActionRestartDeployment,
		},
		"123",
	)

	if err != nil {
		t.Fatalf("expected nil got %v", err)
	}

	if executor.called {
		t.Fatal("executor must not run when approval is required")
	}

	if !approval.requested {
		t.Fatal("expected approval to be requested")
	}
}

func TestServiceProcessInvalidJob(
	t *testing.T,
) {

	service, _, _, _ := newTestService(
		policy.Decision{Allowed: true},
	)

	err := service.Process(
		context.Background(),
		Job{},
		"123",
	)

	if err == nil {
		t.Fatal("expected validation error for empty job")
	}
}
