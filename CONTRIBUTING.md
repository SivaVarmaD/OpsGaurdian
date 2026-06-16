# Contributing to OpsGuardian

Thanks for your interest in improving OpsGuardian!

## Development setup

```bash
go mod tidy
docker compose up -d postgres redis
go run ./cmd/opsguardian-api
```

## Before opening a pull request

Please make sure the following pass locally:

```bash
gofmt -l .        # no output
go vet ./...
go test ./internal/...
```

## Guidelines

- Keep the package graph **acyclic**. Handlers depend on services; services depend on
  repository interfaces; cross-domain coupling goes through interfaces.
- Add or update a unit test for any behavioural change.
- Conventional, descriptive commit messages are appreciated.
- New configuration must be documented in `.env.example`.

## Project layout

See [README.md](README.md#-repository-structure) for the directory overview and
[docs/architecture.md](docs/architecture.md) for the design principles.
