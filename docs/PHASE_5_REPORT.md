# Phase 5 — Findings and reports

**Status:** Complete  
**Date:** 2026-12-28

## Implemented

- Deterministic grouping of request-level differences.
- Group keys based on endpoint path, diff path, and diff kind.
- Finding counts and up to five representative request IDs.
- JSON report findings section.
- Markdown report output.
- Terminal text report output.
- Grouping unit test proving 100 repeated failures become one finding.

## Usage

JSON remains the default:

```bash
go run ./cmd/traffic-replay replay \
  -recordings ./recordings \
  -old http://127.0.0.1:8101 \
  -candidate http://127.0.0.1:8102 \
  -format json \
  -output replay-report.json
```

Markdown for a pull request or human review:

```bash
go run ./cmd/traffic-replay replay \
  -recordings ./recordings \
  -old http://127.0.0.1:8101 \
  -candidate http://127.0.0.1:8102 \
  -format markdown \
  -output replay-report.md
```

## End-to-end verification

The report was generated against real baseline and candidate Go services:

```text
replayed=3 same=2 different=1 errors=0
```

The missing `active` field was reported as one actionable finding at `$.active`.

## Phase 5 exit gate

Passed:

- Repeated request differences collapse into one finding.
- Findings include count, cause key, examples, and old/new values.
- JSON, Markdown, and terminal formats are available.
- Unit tests, `go test`, and `go vet` pass.
- The actual replay workflow produces a concise grouped report.

Phase 5 is complete. Phase 6 can begin with GitHub Actions and pull-request comments.
