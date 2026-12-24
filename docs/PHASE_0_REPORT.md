# Phase 0 — Discovery and validation report

**Status:** Engineering work complete; human validation pending  
**Date:** 2026-12-24

## Phase objective

Confirm that a small backend team needs a simpler way to compare real API behavior before release, and establish a safe, repeatable demo target for the rest of the project.

## Completed evidence

### 1. Demo application

The repository now contains a local FastAPI service with:

- `/health` for a basic smoke check.
- `/users/{user_id}` and `/users` for stable JSON responses.
- `/clock` for intentional timestamp noise.
- `/slow` for latency comparison.
- Five environment-controlled regression modes documented in [`demo_api/BUGS.md`](../demo_api/BUGS.md).

The app is deliberately local and synthetic. No production data or external service is required.

### 2. Existing-tool desk review

#### GoReplay

GoReplay is strongest at network-level HTTP capture and replay. Its official documentation describes raw HTTP capture, file-based replay, filtering, rewriting, and replay to another HTTP target. It is not an application-aware regression report by itself; the user still needs to define how responses and state are verified.

Observed friction relevant to this project:

- Capture commonly happens at a network interface or after TLS termination, which adds infrastructure and privilege requirements.
- Captures are lower-level artifacts and need filtering, rewriting, masking, and environment preparation.
- The workflow is powerful for traffic realism and load/shadow replay, but it does not center a FastAPI middleware setup or a pull-request-friendly behavioral report.

#### Diffy

Diffy is closest to the behavior-comparison part of the proposed product. Its documented model sends the same request to a candidate, a primary, and a secondary known-good instance. Differences between the two known-good instances become noise, while candidate-versus-primary differences become regression signals. It includes an overview, endpoint drill-down, noise, transformations, and run history views.

Observed opportunity:

- The three-instance comparison model validates the planned baseline-A/baseline-B approach.
- The product can be narrower and easier to adopt for FastAPI teams by starting with middleware capture, redaction by default, Docker Compose, and a focused CLI/GitHub report.
- The project should not compete on generic high-volume traffic replay; its initial wedge is safe setup plus actionable release feedback.

### 3. Product gap statement

> For small FastAPI teams, Traffic Replay Tool turns a redacted sample of real GET traffic into a safe, pull-request-ready old-versus-new behavior report, with automatic noise filtering and minimal setup.

This is a hypothesis, not a market-proven conclusion, until the interviews are completed.

### 4. Initial validation target

The first demo should show this sequence:

1. Start the baseline demo API.
2. Capture representative GET requests.
3. Store only redacted recording data.
4. Start the candidate API with one bug mode.
5. Replay the same request set against both versions.
6. Identify the bug while ignoring `/clock.now` as noise.
7. Produce one concise report with the endpoint, changed path, old value, new value, and severity.

## Human validation still required

The project plan calls for 10 developer/team interviews. Those cannot be completed from the repository without contacting real people, and no interview results are being fabricated here.

The interview form is in [`docs/INTERVIEW_GUIDE.md`](INTERVIEW_GUIDE.md). Record each conversation in [`docs/interviews/`](interviews/) using the template. Phase 0 should be marked fully validated after 10 conversations, or after the owner explicitly decides to proceed with fewer and documents why.

## Phase 0 exit decision

### Engineering exit

Passed:

- Repository scaffold exists.
- Demo FastAPI service exists.
- Postgres Compose configuration exists.
- Five reproducible bug fixtures exist.
- Noise fixture exists.
- Product gap hypothesis is written.
- Existing-tool comparison is documented.

### Research exit

Pending:

- 10 developer/team interviews.
- Evidence that at least one team would allow redacted traffic capture.
- Evidence that setup/reporting pain is significant enough to justify a new tool.

### Recommended next action

Begin Phase 1 implementation while interviews run in parallel. Phase 1 should not connect to production; it should use only the local demo and synthetic fixtures until the privacy model has been reviewed.
