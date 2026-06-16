APP_NAME=opsguardian-api

run:
	go run ./cmd/opsguardian-api

run-worker:
	go run ./cmd/remediation-worker

build:
	go build -o bin/$(APP_NAME) ./cmd/opsguardian-api
	go build -o bin/remediation-worker ./cmd/remediation-worker

test:
	go test ./internal/...

vet:
	go vet ./...

fmt:
	go fmt ./...

docker-up:
	docker compose up -d

docker-down:
	docker compose down

docker-build:
	docker compose build

integration-up:
	docker compose \
	-f docker-compose.integration.yml \
	up -d

integration-down:
	docker compose \
	-f docker-compose.integration.yml \
	down

integration-test:
	go test -tags=integration ./tests/integration/... -v

integration:
	make integration-up
	sleep 15
	make integration-test
	make integration-down

e2e-test:
	go test -tags=integration \
	./tests/integration/... \
	-run "TestIncidentLifecycle" \
	-v

full-test:
	go test ./internal/...
	make integration
	make e2e-test

clean:
	rm -rf bin dist

.PHONY: run run-worker build test vet fmt docker-up docker-down docker-build \
	integration-up integration-down integration-test integration e2e-test \
	full-test clean
