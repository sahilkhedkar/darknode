# Phase 8 — Trial validation

**Status:** Technical trial harness complete; external validation pending  
**Date:** 2026-12-29

## Implemented

- Clean-module build smoke test.
- Local capture → storage → replay trial harness.
- Three representative local trial profiles: basic endpoint, health endpoint, and noisy timestamp endpoint.
- Trial checklist and result template.
- Safety rule excluding production data and secrets from trials.

Run the local harness with:

```bash
./scripts/trial-smoke.sh
```

## External validation boundary

The project plan requires three real projects to install and reuse the tool. That requires external teams and cannot be completed honestly from this repository alone. No external trial results are being fabricated.

The external exit gate remains:

- Three real projects complete one replay.
- Setup time and failures are recorded.
- Feedback is mapped to prioritized issues.
- Reuse without a reminder is measured.

Phase 8 engineering readiness is complete; the external adoption gate is pending participant access.
