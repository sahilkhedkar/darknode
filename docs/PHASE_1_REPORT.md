# Phase 1 — Capture and storage

**Status:** Complete  
**Date:** 2026-12-25

## Implemented

- Go demo HTTP API with five deliberate regression modes.
- Go reverse-proxy capture service.
- GET-only request capture.
- Configurable sampling rate.
- Non-blocking bounded recorder queue.
- Fail-open request path when the queue is full or storage fails.
- Redaction before queue submission.
- Sensitive header protection for authorization, cookies, tokens, and API keys.
- Email, phone, and token redaction in paths, query strings, headers, and response bodies.
- Compressed response-body files using gzip.
- JSON metadata files with schema version and timing data.
- Initial Postgres schema and indexes.
- Optional Postgres metadata persistence through `database/sql` and pgx.
- Configurable dot-path JSON redaction, including `*` wildcards.
- Graceful HTTP shutdown that flushes the recorder queue.
- Recorder counters for queued, persisted, dropped, and failed records.
- Docker Compose stack for Postgres, demo API, and capture proxy.

## Local verification

```text
go test ./...  PASS
go vet ./...   PASS
```

The test suite verifies:

- GET responses are forwarded and recorded.
- Redacted values do not appear in stored records.
- Authorization and cookie headers are protected.
- POST requests are forwarded but not recorded.
- Configured JSON paths are redacted without changing unrelated fields.
- Recorder shutdown flushes queued records, including a 1,000-record test.

## Usage

```bash
go run ./cmd/demo-api
go run ./cmd/traffic-replay -listen :8080 -upstream http://127.0.0.1:8000 -recordings ./recordings
curl http://127.0.0.1:8080/users/1
```

## Phase 1 exit gate

Passed:

- Real Postgres integration test passes against the Compose database.
- The proxy exposes recorder metrics at `/metrics`.
- The 1,000-record test passes.
- The capture benchmark passes at approximately 21.85 µs per request in the local in-memory benchmark.
- A live proxy request produced a persisted file reference and a Postgres metadata row.
- `go test ./...` passes.
- `go vet ./...` passes.

Phase 1 is complete. Phase 2 can begin with replay infrastructure.
