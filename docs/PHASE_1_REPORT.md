# Phase 1 — Capture and storage

**Status:** Core implementation complete  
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

## Usage

```bash
go run ./cmd/demo-api
go run ./cmd/traffic-replay -listen :8080 -upstream http://127.0.0.1:8000 -recordings ./recordings
curl http://127.0.0.1:8080/users/1
```

## Remaining Phase 1 work

- Connect the file-store metadata path to Postgres persistence.
- Add an explicit lifecycle/shutdown integration for long-running deployments.
- Add a 1,000-request benchmark.
- Add configurable JSON-path redaction.
- Add production-grade metrics for queue drops, storage errors, and capture latency.
