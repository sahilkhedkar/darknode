# Decision log

## ADR-001 — Start with a deterministic local demo API

**Date:** 2026-12-24  
**Status:** Accepted

### Decision

Use a small Go HTTP service with environment-controlled intentional bugs as the first validation target.

### Why

The project needs a repeatable target for capture, replay, diffing, noise filtering, and benchmarks. A deterministic local service avoids depending on external APIs and makes failures safe to reproduce.

### Consequences

- The demo does not represent every production API pattern.
- Bugs can be reproduced in CI and during development.
- The service must remain simple enough that behavior differences are obvious.

## ADR-002 — Keep write replay out of the initial foundation

**Date:** 2026-12-24  
**Status:** Accepted

The initial scaffold supports read-only GET workflows. Write replay requires stronger database snapshot and side-effect isolation guarantees, so it remains behind the Phase 7 decision gate.

## ADR-003 — Use Go for the complete core implementation

**Date:** 2026-12-25  
**Status:** Accepted

The capture proxy, recorder, storage adapters, replay engine, diff engine, CLI, and dashboard API will be implemented in Go. The proxy architecture keeps the core framework-neutral and avoids maintaining separate language-specific implementations as the product expands.

## ADR-004 — Position V1 around safe release feedback, not load testing

**Date:** 2026-12-24  
**Status:** Accepted for validation

GoReplay already covers realistic HTTP capture/replay and load-oriented workflows. V1 will focus on the smaller team's release decision: a redacted recording, deterministic old-versus-new comparison, noise filtering, and a clear PR report. This positioning remains a hypothesis until interviews confirm it.
