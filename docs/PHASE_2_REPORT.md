# Phase 2 — Replay infrastructure

**Status:** Complete  
**Date:** 2026-12-26

## Implemented

- File recording loader with metadata validation.
- Gzip response-body loader with path-traversal protection.
- Bounded concurrent replay runner.
- Per-request timeout handling.
- Old and candidate base URL routing.
- GET-only replay enforcement.
- Old/candidate status and body capture.
- `same`, `different`, and `replay-error` classifications.
- JSON replay report output.
- One-command CLI:

```bash
go run ./cmd/traffic-replay replay \
  -recordings ./recordings \
  -old http://127.0.0.1:8101 \
  -candidate http://127.0.0.1:8102 \
  -output replay-report.json
```

- Isolated old/candidate Compose definition in `docker-compose.replay.yml`.

## Verification

- Unit tests pass for old/candidate comparison.
- Non-GET recordings are rejected as replay errors.
- Timeout failures are reported as replay errors.
- Malformed recording metadata is rejected by the loader.
- Replay ran against real old and candidate Go demo APIs.
- End-to-end result: 3 recordings replayed, 1 unchanged, 2 different, 0 errors.
- The intentional `missing-field` candidate bug was detected.

## Phase 2 boundary

The runner intentionally reports all old-versus-candidate body differences, including timestamps. Automatic baseline A/B noise filtering belongs to Phase 3.
