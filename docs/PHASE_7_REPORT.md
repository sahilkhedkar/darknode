# Phase 7 — Reliability hardening

**Status:** Complete  
**Date:** 2026-12-29

## Implemented

- Maximum replay response-body size.
- Prompt cancellation during job dispatch and request execution.
- Bounded replay concurrency tests.
- Oversized-response failure classification.
- Repeatable replay behavior tests.
- Isolated replay network with Docker internal networking.
- Read-only replay containers.
- Dropped Linux capabilities and `no-new-privileges` for replay services.
- Explicit write-replay safety boundary: writes remain disabled unless a future phase supplies a disposable database snapshot and reset mechanism.

## Verification

- `go test ./...` passes.
- `go vet ./...` passes.
- Reliability tests cover cancellation, body limits, and concurrency bounds.
- Replay Compose configuration validates.
- Existing read-only end-to-end replay remains the supported workflow.

## Write-replay decision gate

Write replay is intentionally not enabled by a generic flag. It requires all of the following before implementation:

1. A disposable database snapshot per run.
2. A verified reset before every old/candidate execution.
3. Default-deny outbound networking.
4. Explicit side-effect mocks.
5. Repeatability tests proving state is identical before each version.

Phase 7 is complete on the reliability-hardening track. Write replay remains safely deferred until those prerequisites exist.
