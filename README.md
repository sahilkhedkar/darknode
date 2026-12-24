# Traffic Replay Tool

Traffic Replay Tool is a Go-based system that records safe HTTP traffic and compares an old API version with a candidate version before release.

## Current status

Phase 1 is in progress. The repository now contains a Go demo API, a Go capture proxy, redaction rules, a bounded asynchronous recorder, compressed file storage, optional Postgres metadata persistence, and capture metrics.

## Requirements

- Go 1.27+
- Docker and Docker Compose

## Run locally

Run the demo API:

```bash
go run ./cmd/demo-api
```

Run the capture proxy in another terminal:

```bash
go run ./cmd/traffic-replay -listen :8080 -upstream http://127.0.0.1:8000 -recordings ./recordings
```

Send a safe read request through the proxy:

```bash
curl http://127.0.0.1:8080/users/1
find recordings -type f
```

For Postgres metadata persistence, add:

```bash
go run ./cmd/traffic-replay \
  -upstream http://127.0.0.1:8000 \
  -recordings ./recordings \
  -postgres-dsn 'postgres://traffic_replay:traffic_replay_local_only@127.0.0.1:5432/traffic_replay?sslmode=disable' \
  -redact-json-paths 'user.email,items.*.token'
```

Run the full local stack:

```bash
docker compose up --build
```

The demo API is available through the capture proxy at `http://127.0.0.1:8080`.

Activate a deliberate candidate bug with:

```bash
DEMO_BUG_MODE=missing-field docker compose up --build
```

## Test and format

```bash
gofmt -w cmd internal
go test ./...
go vet ./...
```

## Project documents

- [Project roadmap](PROJECT_ROADMAP.md)
- [Phase 0 report](docs/PHASE_0_REPORT.md)
- [Demo bug manifest](demo_api/BUGS.md)
- [Database schema](migrations/001_initial.sql)

## Safety boundary

V1 captures only `GET` requests. Redaction occurs before a record is submitted to the storage queue. Replay infrastructure will use isolated local services with outbound network access disabled by default. Do not connect production traffic until the privacy and isolation tests are complete.
