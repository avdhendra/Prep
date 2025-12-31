# IoT Fleet Platform (Go Microservices)

A production-grade scaffold for an IoT Fleet Management Platform — *not ecommerce* — featuring:
- **Microservices**: auth, device-registry, telemetry-ingest, command-gateway (WebSocket), api-gateway (gRPC+REST), analytics, notifier
- **Stack**: Go 1.22+, PostgreSQL, Redis, Kafka (Confluent Platform), gRPC, Protocol Buffers
- **Patterns**: Repository pattern, clean-ish layering, circuit breaker (gobreaker), request tracing, graceful shutdown
- **Messaging**: Kafka topics (`telemetry.raw`, `telemetry.enriched`, `device.commands`, `alerts.events`)
- **Auth**: JWT-based auth service with Redis-backed sessions
- **WebSocket**: Command Gateway maintains device connections + broadcasts commands
- **DB**: >20 tables across services via migrations

> This is a **complete scaffold** meant for rapid iteration. Swap stubs with your domain logic.

## Quick start

### Requirements
- Docker & Docker Compose
- Go 1.22+
- Make

### Bring up infrastructure
```bash
make infra-up
```
Services: PostgreSQL, Redis, Kafka (Confluent), Schema Registry.

### Generate protobufs & run services
```bash
make proto
make run-all
```
Visit API Gateway REST at `http://localhost:8080` and WS gateway at `ws://localhost:8090/ws`.

### Useful targets
```bash
make help
```

## Services

- `auth`: login, tokens, user/tenant/role management
- `device-registry`: devices, fleets, firmware, maintenance
- `telemetry-ingest`: reads telemetry from Kafka (`telemetry.raw`), persists readings
- `command-gateway`: WebSocket hub for device command dispatch via Kafka `device.commands`
- `api-gateway`: REST over gRPC to aggregate calls; issues gRPC to services using circuit breakers
- `analytics`: streams from `telemetry.enriched` for aggregates / rules (stubbed)
- `notifier`: sends alert notifications (email/webhook; stubbed)

## Databases (PostgreSQL) – >20 tables

Auth: `tenants, users, roles, permissions, user_roles, api_keys, sessions`  
Device: `devices, device_models, device_firmware, fleets, fleet_devices, maintenance_records`  
Telemetry: `telemetry_types, telemetry_readings, locations, geofences, trips, trip_points, commands, command_logs, alerts, alert_rules, alert_notifications, webhooks`

## Kafka Topics

- `telemetry.raw` — device -> ingest
- `telemetry.enriched` — ingest -> analytics
- `device.commands` — api/analytics -> devices via Command Gateway
- `alerts.events` — analytics -> notifier

## Local development notes

- All configs come from env (see `.env.example`). Defaults provided for local.
- Replace TODO sections with real business logic.
- This repo uses a **single `go.mod`** with multiple binaries under `cmd/*` for simplicity.

## License
MIT
