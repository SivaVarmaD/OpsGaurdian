# Running OpsGuardian

This guide covers everything needed to run, demo, and publish OpsGuardian.
The default configuration runs **fully locally with no secrets**.

---

## ✅ Manual steps checklist

Most of these are one-time. For the Docker demo, only Docker is required.

| # | Step | Required for | Command |
| - | ---- | ------------ | ------- |
| 1 | Install Docker Desktop | Demo | — |
| 2 | (Local builds) Install Go 1.25+ | Local run / tests | — |
| 3 | Generate `go.sum` | Local build, CI, clean Docker build | `go mod tidy` |
| 4 | Create your env file | Local run | `cp .env.example .env` |
| 5 | (Optional) AI runbooks | AI feature | set `LLM_API_KEY` in `.env` |
| 6 | (Optional) Slack alerts | Notifications | set `SLACK_WEBHOOK_URL` in `.env` |
| 7 | Set your GitHub remote | Publishing | see below |

> **About `go.sum`:** the repo ships with an empty `go.sum`. Run `go mod tidy` once
> (needs internet) to populate it before building locally or committing. The module
> path in `go.mod` is `github.com/SivaVarmaD/OpsGuardian` — if you fork under a
> different name, update `go.mod` and the imports accordingly.

---

## 🚀 Option A — One-command Docker demo (recommended)

```bash
docker compose up --build
```

This starts **Postgres + Redis + API + worker**, runs database migrations
automatically, and seeds sample data. Open <http://localhost:8080>.

- The worker runs with `REMEDIATION_DRY_RUN=true`, so it logs the remediation it
  *would* perform instead of touching a real cluster — perfect for a laptop demo.
- Reset everything: `docker compose down -v`.

Trigger a live self-healing run:

```bash
curl -X POST http://localhost:8080/api/v1/alerts \
  -H "Content-Type: application/json" \
  -d '{"alerts":[{"status":"firing","labels":{"alertname":"PodCrashLooping","service":"payments","severity":"critical"}}]}'
```

---

## 💻 Option B — Run locally with Go

```bash
go mod tidy                              # one-time, generates go.sum
docker compose up -d postgres redis      # just the datastores
cp .env.example .env

go run ./cmd/opsguardian-api             # API + dashboard on :8080
go run ./cmd/remediation-worker          # second terminal; worker + metrics on :9090
```

The API runs migrations on startup. Set `SEED_DEMO_DATA=true` to seed sample incidents.

---

## ☸️ Option C — Kubernetes (Helm)

```bash
helm install opsguardian deployments/helm/opsguardian
helm upgrade opsguardian deployments/helm/opsguardian \
  -f deployments/helm/opsguardian/values-production.yaml
```

In a real cluster, leave `REMEDIATION_DRY_RUN` unset so the worker performs actual
deployment restarts/scales (governed by the RBAC `Role` in the chart).

---

## 🧪 Tests

```bash
go test ./internal/...     # unit tests, no external services
make integration           # Docker-based integration suite (-tags=integration)
go vet ./...               # static analysis
gofmt -l .                 # should print nothing
```

---

## 📤 Publish to GitHub

```bash
# from the project root
go mod tidy                 # commit a real go.sum
git init                    # if not already a repo
git add .
git commit -m "OpsGuardian Lite: self-healing SRE platform"
git branch -M main
git remote add origin https://github.com/SivaVarmaD/OpsGuardian.git
git push -u origin main
```

The CI workflow (`.github/workflows/ci.yml`) will run fmt, vet, unit tests, and build
both binaries on every push. To enable the Docker publishing workflow, add
`DOCKERHUB_USERNAME` and `DOCKERHUB_TOKEN` as repository secrets.

---

## 🛠️ Troubleshooting

| Symptom | Fix |
| --- | --- |
| `missing go.sum entry` | Run `go mod tidy`. |
| Port 8080/5432/6379 in use | Stop the conflicting service or change the port in `docker-compose.yml`. |
| Dashboard empty | Ensure `SEED_DEMO_DATA=true` (default in compose) or POST an alert. |
| Worker exits immediately | It waits for Postgres/Redis; compose handles ordering via healthchecks. |
| AI runbook returns an error | Set a valid `LLM_API_KEY`, or ignore — it's optional. |
