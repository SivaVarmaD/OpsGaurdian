<div align="center">

# 🛡️ OpsGuardian Lite

### Self-Healing SRE Platform for Kubernetes

A cloud-native platform that ingests alerts, opens incidents, evaluates remediation
policy, and **auto-heals** workloads — with an AI runbook assistant, full observability,
and a live operations dashboard.

![Go](https://img.shields.io/badge/Go-1.25-00ADD8?logo=go&logoColor=white)
![Kubernetes](https://img.shields.io/badge/Kubernetes-Helm-326CE5?logo=kubernetes&logoColor=white)
![Prometheus](https://img.shields.io/badge/Observability-Prometheus%20%2B%20Grafana-E6522C?logo=prometheus&logoColor=white)
![License](https://img.shields.io/badge/License-MIT-green)
![CI](https://img.shields.io/badge/CI-GitHub%20Actions-2088FF?logo=githubactions&logoColor=white)

</div>

<p align="center">
  <img src="docs/dashboard-preview.svg" alt="OpsGuardian dashboard" width="900" />
</p>

---

## ✨ Run it in one command

> Requires Docker Desktop. No Go, Node, or database setup needed.

```bash
docker compose up --build
```

Then open **<http://localhost:8080>** — the dashboard is seeded with sample incidents and
self-healing activity so it looks alive immediately.

| Service | URL |
| --- | --- |
| 🖥️  Dashboard (UI) | <http://localhost:8080> |
| ❤️  Health / Readiness | `/health` · `/ready` · `/dependencies` · `/version` |
| 📈  API Prometheus metrics | <http://localhost:8080/metrics> |
| ⚙️  Worker metrics | <http://localhost:9090/metrics> |

To stop and reset: `docker compose down -v`.

---

## 🧠 What it does

OpsGuardian closes the loop from **alert → incident → automated remediation → audit**:

1. **Ingest** — Alertmanager webhooks hit `/api/v1/alerts`; deduplicated incidents are
   persisted to PostgreSQL.
2. **Queue** — a `RemediationEvent` is published to a **Redis Stream**.
3. **Decide** — the worker validates the job and runs it through a **policy engine**
   (severity allow-lists, service block-lists, maintenance windows, human approval gates).
4. **Heal** — an executor restarts/scales the Kubernetes Deployment (or runs in **dry-run**
   mode locally), with an **exponential-backoff retry engine** and a **dead-letter queue**.
5. **Explain** — every action is **audited**, operators are **notified** (Slack/email), and
   an **AI runbook** can be generated for the incident.

## 🏛️ Architecture

```text
                 Alertmanager
                       │
                       ▼
              OpsGuardian API ───────────────▶  Embedded Dashboard (/)
                       │
             ┌─────────┴─────────┐
             ▼                   ▼
      PostgreSQL          Redis Streams
                                 │
                                 ▼
                       Remediation Worker
                                 │
            ┌────────────┬───────┴───────┬─────────────┐
            ▼            ▼               ▼             ▼
      Policy Engine  Approval       Kubernetes     Retry / DLQ
                      Workflow       Executor
            └────────────┴───────┬───────┴─────────────┘
                                 ▼
                  Audit Log · Notifications · AI Runbooks
```

The codebase follows a strict **Handler → Service → Repository** layering with an acyclic
package graph (interfaces decouple `policy`/`remediation` and `incidents`/`notifier`).

## 🧰 Tech stack

| Layer | Technology |
| --- | --- |
| Language | Go 1.25 (Gin, pgx, go-redis) |
| Storage | PostgreSQL · Redis Streams |
| Orchestration | Kubernetes · Helm · custom RBAC, HPA, PDB, NetworkPolicy |
| Observability | Prometheus rules + ServiceMonitors · Grafana dashboard |
| AI | OpenAI-compatible runbook generation |
| CI/CD | GitHub Actions (lint, vet, test, build, Docker, release) · Dependabot |
| Testing | Unit tests + Docker-Compose integration suite |

## 📡 API reference

```text
# Operational
GET  /                      Dashboard (embedded SPA)
GET  /health /ready         Liveness / readiness
GET  /dependencies          DB + Redis reachability
GET  /version /metrics      Build info / Prometheus metrics

# Incidents
POST /api/v1/incidents      Create an incident (returns the stored incident)
GET  /api/v1/incidents      List incidents
GET  /api/v1/incidents/:id  Get one incident

# Alerts & self-healing
POST /api/v1/alerts                 Alertmanager webhook (triggers remediation)
GET  /api/v1/remediations           Remediation audit feed
POST /api/v1/approvals/:id/approve  Approve a gated remediation
POST /api/v1/approvals/:id/reject   Reject a gated remediation
GET  /api/v1/runbooks/:incidentID   AI-generated runbook
```

### Trigger a live self-healing run

```bash
curl -X POST http://localhost:8080/api/v1/alerts \
  -H "Content-Type: application/json" \
  -d '{"alerts":[{"status":"firing","labels":{"alertname":"PodCrashLooping","service":"payments","severity":"critical"}}]}'
```

Watch the **Self-Healing Activity** feed on the dashboard update as the worker processes it.

## 🗂️ Repository structure

```text
OpsGuardian/
├── cmd/                     # API + worker entrypoints
├── internal/
│   ├── ai/ alertmanager/ app/ approval/ config/ database/
│   ├── incidents/ notifier/ policy/ queue/ remediation/
│   ├── runbook/ seed/ server/ (+ embedded web/ dashboard) version/
├── sql/                     # Ordered, idempotent migrations
├── deployments/helm/        # Production-grade Helm chart
├── monitoring/              # Prometheus rules, ServiceMonitors, Grafana
├── tests/integration/       # Docker-Compose integration tests
├── docs/                    # Architecture, flow, security
└── .github/workflows/       # CI, Docker, release, integration
```

## 💻 Local development (without Docker)

```bash
# 1. Generate the checksum file (one time, needs internet)
go mod tidy

# 2. Start Postgres + Redis (or point .env at your own)
docker compose up -d postgres redis

# 3. Configure environment
cp .env.example .env

# 4. Run the API (serves the dashboard on :8080) and the worker
go run ./cmd/opsguardian-api
go run ./cmd/remediation-worker      # in a second terminal
```

## ✅ Testing

```bash
go test ./internal/...          # unit tests (no external services)
make integration                # spins up Postgres+Redis, runs integration suite
go vet ./...                    # static analysis
```

## ☸️ Kubernetes deployment

```bash
helm install opsguardian deployments/helm/opsguardian
# production overlay (autoscaling, ingress, approval gate):
helm upgrade opsguardian deployments/helm/opsguardian \
  -f deployments/helm/opsguardian/values-production.yaml
```

## 🔧 Before you push / run

See **[RUN.md](RUN.md)** for the full setup guide and the short list of manual steps
(generate `go.sum`, set the GitHub remote, optional API keys). The defaults run fully
locally with **no secrets required**.

## 📄 License

[MIT](LICENSE) © Siva Varma D
