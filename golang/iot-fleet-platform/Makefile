SHELL := /bin/bash
GO := go

SERVICES := auth device-registry telemetry-ingest command-gateway api-gateway analytics notifier

help:
	@echo "Targets:"
	@echo "  infra-up        - Start postgres/redis/kafka via docker-compose"
	@echo "  infra-down      - Stop infra"
	@echo "  migrate         - Run SQL migrations (all services)"
	@echo "  proto           - Generate gRPC stubs"
	@echo "  run-<svc>       - Run a single service (e.g., run-auth)"
	@echo "  run-all         - Run all services (dev)"
	@echo "  test            - Run unit tests"

infra-up:
	docker compose up -d

infra-down:
	docker compose down -v

proto:
	protoc --go_out=. --go-grpc_out=. proto/**/*.proto

migrate:
	@for svc in $(SERVICES); do \
	  echo "Migrating $$svc"; \
	  goose -dir db/migrations/$$svc postgres "host=$${PGHOST:-localhost} port=$${PGPORT:-5432} user=$${PGUSER:-postgres} password=$${PGPASSWORD:-postgres} dbname=$${PGDATABASE:-fleet} sslmode=disable" up; \
	done

run-all: $(SERVICES:%=run-%)

$(SERVICES:%=run-%):
	@svc=$(@:run-%=%); echo "Running $$svc"; $(GO) run ./cmd/$$svc

test:
	$(GO) test ./... -count=1
