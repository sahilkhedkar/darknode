# Phase 4 — Privacy and retention

**Status:** Complete  
**Date:** 2026-12-27

## Implemented

- Email, phone, bearer token, API key, authorization, cookie, and token-header redaction.
- Configurable JSON-path redaction with wildcards.
- Redaction preview command.
- Maximum persisted response-body size with safe replacement for oversized bodies.
- File retention scanning with dry-run mode.
- File deletion for expired recordings.
- Optional Postgres metadata retention and deletion.
- Path-traversal protection when loading compressed bodies.
- Secure recording directory and file permissions.
- Security tests proving secrets and oversized bodies do not reach records.

## Commands

Preview redaction without writing anything:

```bash
go run ./cmd/traffic-replay redact-preview \
  -value 'email=ada@example.test token=secret' \
  -redact-json-paths 'profile.phone'
```

Preview expiry cleanup:

```bash
go run ./cmd/traffic-replay cleanup \
  -recordings ./recordings \
  -retention 30d
```

Apply cleanup explicitly:

```bash
go run ./cmd/traffic-replay cleanup \
  -recordings ./recordings \
  -retention 30d \
  -apply
```

## Verification

- Privacy tests pass for headers, query strings, JSON fields, and oversized bodies.
- Retention tests pass for dry-run and deletion behavior.
- `go test ./...` passes.
- `go vet ./...` passes.

Phase 4 is complete. Phase 5 can begin with grouped findings and actionable CLI reports.
