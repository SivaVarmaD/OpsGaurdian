// Package seed inserts a small set of demonstration records so the dashboard
// looks alive on first launch. It is a no-op when the database already contains
// incidents, and is only invoked when SEED_DEMO_DATA=true.
package seed

import (
	"context"
	"log"
	"time"

	"github.com/SivaVarmaD/OpsGuardian/internal/database"
	"github.com/google/uuid"
)

type sample struct {
	title       string
	service     string
	severity    string
	description string
	remStatus   string
	remMessage  string
}

var samples = []sample{
	{
		title:       "Pod CrashLoopBackOff on payments",
		service:     "payments",
		severity:    "critical",
		description: "payments-api pods are restarting repeatedly after the latest rollout.",
		remStatus:   "success",
		remMessage:  "restarted deployment payments",
	},
	{
		title:       "p99 latency above SLO on checkout",
		service:     "checkout",
		severity:    "high",
		description: "p99 request latency exceeded 800ms for 5 minutes.",
		remStatus:   "success",
		remMessage:  "restarted deployment checkout",
	},
	{
		title:       "Elevated 5xx error rate on search",
		service:     "search",
		severity:    "medium",
		description: "5xx error ratio crossed the 2% warning threshold.",
		remStatus:   "success",
		remMessage:  "restarted deployment search",
	},
	{
		title:       "Cache miss spike on marketing-site",
		service:     "marketing-site",
		severity:    "low",
		description: "Minor increase in cache miss rate; below auto-remediation policy.",
		remStatus:   "blocked",
		remMessage:  "severity not permitted",
	},
}

// Demo seeds sample incidents and remediation audit entries. It is idempotent:
// if any incident already exists, it does nothing.
func Demo(
	ctx context.Context,
	db *database.Postgres,
) error {

	var count int

	if err := db.Pool.QueryRow(
		ctx,
		"SELECT COUNT(*) FROM incidents",
	).Scan(&count); err != nil {
		return err
	}

	if count > 0 {
		return nil
	}

	now := time.Now()

	for idx, s := range samples {

		id := uuid.NewString()
		createdAt := now.Add(-time.Duration(idx) * 9 * time.Minute)

		if _, err := db.Pool.Exec(
			ctx,
			`
			INSERT INTO incidents (
				id, title, severity, status, service_name, description, created_at
			)
			VALUES ($1,$2,$3,$4,$5,$6,$7)
			`,
			id,
			s.title,
			s.severity,
			"open",
			s.service,
			s.description,
			createdAt,
		); err != nil {
			return err
		}

		if s.remStatus == "" {
			continue
		}

		if _, err := db.Pool.Exec(
			ctx,
			`
			INSERT INTO remediation_audit (
				incident_id, service_name, action, status, message, created_at
			)
			VALUES ($1,$2,$3,$4,$5,$6)
			`,
			id,
			s.service,
			"restart_deployment",
			s.remStatus,
			s.remMessage,
			createdAt.Add(90*time.Second),
		); err != nil {
			return err
		}
	}

	log.Printf("seed: inserted %d demo incidents", len(samples))

	return nil
}
