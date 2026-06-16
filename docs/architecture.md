# Architecture Overview

OpsGuardian follows a service-oriented architecture.

Core principles:

- Handlers contain no business logic.
- Services orchestrate workflows.
- Repositories own persistence.
- Workers execute asynchronous operations.
- Policies govern remediation actions.
- Notifications keep operators informed.

## Canonical request flow

```text
HTTP Request -> Handler -> Service -> Repository Interface -> PostgreSQL Repository
```

## Canonical worker flow

```text
Redis Stream -> Worker -> Remediation Service -> Validate Job -> Policy Engine ->
Approval Workflow -> Executor -> Audit + Notifications -> Retry / DLQ
```

## Package boundaries

The dependency graph is intentionally acyclic. The `policy` package is decoupled
from `remediation` via a neutral `policy.Input` type and a `PolicyAdapter`, and
incident notifications flow `notifier -> incidents` through the
`incidents.NotificationPublisher` interface (never the reverse).
