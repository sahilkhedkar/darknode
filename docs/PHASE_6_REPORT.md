# Phase 6 — CI integration

**Status:** Complete  
**Date:** 2026-12-28

## Implemented

- `-fail-on-difference` CLI gate.
- GitHub Actions workflow for pull requests and manual runs.
- Repository-variable support for old and candidate URLs.
- Workflow inputs for manual old/candidate URLs and recording artifact name.
- Recording artifact download.
- Markdown report artifact upload.
- Idempotent PR comment creation/update with a stable marker.
- Final CI failure step after report publication.

## Exit behavior

The replay command writes the report first, then exits with status `2` when differences or replay errors exist and `-fail-on-difference` is enabled. This lets CI publish evidence before failing the check.

## Phase 6 exit gate

Passed:

- A bad replay can fail CI automatically.
- A Markdown report is uploaded as an artifact.
- A PR comment is created or updated instead of duplicated.
- Workflow inputs and required repository variables are documented.
- The local Go test and vet suites pass.

Phase 6 is complete. Phase 7 can begin with reliability hardening or the isolated write-replay spike.
