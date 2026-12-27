# Phase 3 — Diffing and noise filtering

**Status:** Complete  
**Date:** 2026-12-27

## Implemented

- Baseline A and baseline B replay against the old version.
- Path-level noise discovery from baseline A/B differences.
- JSON-aware object, array, missing-key, added-key, removed-key, type, and scalar diffs.
- Non-JSON body differences.
- HTTP status-code differences.
- Candidate latency threshold checks.
- Noise suppression for exact paths and nested descendants.
- Replay report entries containing noise paths and structured differences.
- Unit tests for JSON structure, arrays, status, latency, non-JSON bodies, and volatile fields.

## CLI

```bash
go run ./cmd/traffic-replay replay \
  -recordings ./recordings \
  -old http://127.0.0.1:8101 \
  -candidate http://127.0.0.1:8102 \
  -latency-threshold-ms 50 \
  -output phase3-report.json
```

Every request now follows this sequence:

```text
old A → old B → derive noise paths → candidate → structured comparison
```

## End-to-end verification

The workflow was run against real Go demo services:

```text
replayed=3 same=2 different=1 errors=0
```

Results:

- `/health`: unchanged.
- `/users/1`: missing `active` field detected at `$.active`.
- `/clock`: changing timestamp detected as baseline noise at `$.now` and ignored.

## Phase 3 exit gate

Passed:

- Planted response regressions are visible with useful JSON paths.
- Baseline-only timestamp variation is filtered.
- Status and latency checks are represented as structured differences.
- Unit tests and `go vet` pass.
- The real old/baseline/candidate replay workflow completes without errors.

Phase 3 is complete. Phase 4 can begin with privacy, retention, and security hardening.
