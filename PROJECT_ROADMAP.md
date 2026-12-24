# Traffic Replay Tool — Project Roadmap

**Status:** Planning baseline  
**Source:** `Traffic replay tool project plan.pdf`  
**Schedule assumption:** One person, 15–20 hours/week, 20 weeks  
**Planning date:** 2026-12-24

## 1. What this document does

The attached PDF is treated as the product-plan source, not as an instruction to contact people, access third-party systems, or make release decisions automatically. This document translates that plan into an executable roadmap, technical design, acceptance criteria, and first backlog.

## 2. Product definition

### Problem

Small backend teams ship frequently but often have too little test coverage to know whether a change breaks real API behavior.

### V1 promise

> See what your change breaks before your users do.

### V1 user journey

1. Put the Go capture proxy in front of the API.
2. Run the application and collect a redacted recording of read-only HTTP traffic.
3. Start the old and candidate versions in isolated environments.
4. Replay the same requests against both versions.
5. Run the old version twice to discover naturally varying fields.
6. Compare candidate responses against the stable baseline.
7. Review grouped failures locally or in a GitHub pull-request comment.

### V1 in scope

- HTTP JSON APIs.
- Go HTTP capture proxy for HTTP services.
- `GET` requests only.
- Sampling and background persistence.
- Redaction before data reaches durable storage.
- Postgres metadata and compressed request/response bodies.
- Concurrent replay using Go and `net/http`.
- Docker Compose execution and outbound-network blocking.
- JSON-aware response diffing.
- Automatic noise filtering based on two baseline replays.
- Status-code and latency comparison.
- CLI, GitHub Action, and a small read-only dashboard.

### Explicitly out of scope for V1

- `POST`, `PUT`, `PATCH`, or `DELETE` replay.
- gRPC and WebSockets.
- Load testing or throughput benchmarking.
- General Node.js application support.
- Automatic production capture without an explicit opt-in.
- Sending real email, payment, webhook, or other outbound side effects.

### Post-V1 candidates

- Write replay against a throwaway database snapshot.
- Node.js support.
- Hosted history and team features.
- More framework integrations.

## 3. Release gates

The project should not call itself V1-ready until all of these are true:

- A new HTTP API project can install and configure the Go proxy in under 15 minutes.
- 1,000 requests can be recorded from the demo application.
- One command replays a recording against old and candidate versions.
- Deliberately planted regressions are detected.
- Unchanged code produces no meaningful false alarms in the validation suite.
- Stored data contains no test secrets after redaction.
- Capture adds less than 5 ms at p95 in the benchmark setup.
- Outbound network access is denied by default during replay.
- A bad pull request is automatically flagged by the GitHub Action.
- Three trial projects each install and complete one replay.
- A stranger can run the demo using only the README.

## 4. Proposed system architecture

```text
HTTP API
  -> Go capture proxy
     -> request filter (GET, allowlist, sampling)
     -> in-process redaction
     -> bounded background queue
     -> recorder worker
        -> Postgres metadata
        -> compressed body/object files

Recording + old image + candidate image
  -> replay coordinator
     -> old replay A
     -> old replay B  -- derive volatile/noise paths
     -> candidate replay
     -> comparator
        -> status, latency, headers, JSON body
        -> normalized difference events
        -> grouping/root-cause heuristics
  -> CLI / JSON report / GitHub PR comment / dashboard API
```

### Component responsibilities

| Component | Responsibility | First implementation |
|---|---|---|
| `capture` | Intercept eligible requests without blocking response delivery | Go reverse proxy |
| `redaction` | Remove or replace sensitive values before persistence | Deterministic rules + custom paths |
| `recording-store` | Save searchable metadata and compressed payloads | Postgres + local compressed files |
| `replayer` | Reconstruct safe GET requests and collect responses | Go `net/http` |
| `isolation` | Make replay unable to reach real external services | Docker Compose network policy + mocks |
| `noise` | Identify fields that vary between identical baseline runs | Path-level volatility detector |
| `diff` | Compare stable response behavior | JSON structural diff + status/latency checks |
| `reporting` | Turn request-level results into useful findings | CLI first, then Action and dashboard |
| `dashboard` | Browse runs, groups, and request examples | Small read-only web UI |

### Suggested repository layout

```text
traffic-replay/
├── go.mod
├── cmd/
├── internal/
├── migrations/
├── README.md
├── LICENSE
├── docker-compose.yml
├── Dockerfile
├── src/traffic_replay/
│   ├── capture/
│   ├── redaction/
│   ├── storage/
│   ├── replay/
│   ├── diff/
│   ├── reporting/
│   ├── dashboard/
│   └── cli.py
├── tests/
│   ├── unit/
│   ├── integration/
│   ├── security/
│   └── fixtures/
├── demo_api/
├── examples/
├── .github/workflows/
└── docs/
```

## 5. Core data model

Use stable IDs and explicit schema versions from the beginning.

### `projects`

- `id`
- `name`
- `created_at`
- `retention_days`
- `redaction_policy_version`

### `recordings`

- `id`
- `project_id`
- `source_commit`
- `environment_label`
- `created_at`
- `request_count`
- `status` (`active`, `expired`, `deleted`)

### `requests`

- `id`
- `recording_id`
- `method`
- `path_template` when available
- `url_path`
- `query_json` after redaction
- `request_headers_json` after allowlisting/redaction
- `body_ref` (normally empty for V1 GET)
- `response_body_ref`
- `response_status`
- `response_headers_json`
- `duration_ms`
- `captured_at`
- `schema_version`

### `replay_runs`

- `id`
- `recording_id`
- `old_revision`
- `candidate_revision`
- `started_at`, `finished_at`
- `status`
- `config_json`

### `replay_results`

- `id`
- `run_id`
- `request_id`
- `baseline_a_json`
- `baseline_b_json`
- `candidate_json`
- `noise_paths_json`
- `diff_json`
- `classification` (`unchanged`, `noise-only`, `regression`, `replay-error`)
- `group_id`

Never store raw secrets merely because a later reporting layer will hide them. Redaction occurs before database/file writes.

## 6. Comparison and noise-filtering rules

### Baseline procedure

For every recorded request:

1. Replay against the old version and save response A.
2. Replay the same request against the old version again and save response B.
3. Compare A and B recursively.
4. Mark paths with differing values as volatile for this request or configured endpoint scope.
5. Replay against the candidate version and compare it to the stable parts of the baseline.

### Initial diff behavior

- Compare HTTP status exactly.
- Compare JSON objects and arrays structurally.
- Report missing and added keys.
- Report type changes.
- Report scalar changes at JSON paths.
- Treat configured volatile paths as ignored.
- Compare latency as a warning or threshold breach, not as a body regression.
- Keep headers to a small allowlist; ignore transport-generated headers by default.
- Return `replay-error` separately from an application regression.

### Important guardrails

- A field is not globally ignored just because it was volatile once.
- Volatility scope starts at request ID and may later be promoted by an explicit rule.
- Array matching needs a documented policy; V1 should use index-based comparison unless a user-configured key is supplied.
- If the baseline itself is unstable beyond a configured threshold, mark the result inconclusive rather than silently passing.

## 7. Security and privacy requirements

These are release-blocking requirements, not polish:

- Replay containers have no outbound network route by default.
- External dependencies are mocked or pointed at disposable local services.
- Capture is opt-in and visibly configured.
- Redact email addresses, phone numbers, bearer/API tokens, cookies, authorization headers, and configured JSON paths.
- Replace secrets consistently with deterministic placeholders where correlation is useful.
- Do not log unredacted payloads in errors or debug output.
- Encrypt or restrict stored recordings according to the deployment environment.
- Apply a default retention period and provide deletion by recording/project.
- Include a dry-run redaction preview for local setup.
- Make permissions and GitHub token scopes minimal.
- Add security tests that plant secrets in URLs, headers, JSON, and exception paths.

## 8. Twenty-week execution roadmap

Each block ends in a demoable artifact. The effort budget assumes 15–20 hours/week; if a block slips, defer dashboard polish and write replay before cutting safety or test coverage.

## 8A. Phase overview

| Phase | Weeks | Focus | Primary outcome |
|---|---:|---|---|
| Phase 0 | 1–2 | Discovery and validation | Confirm the problem and define the first usable workflow |
| Phase 1 | 3–4 | Capture and storage | Reliably record redacted HTTP GET traffic through the Go proxy |
| Phase 2 | 5–6 | Replay infrastructure | Replay recordings safely against old and candidate versions |
| Phase 3 | 7–9 | Diffing and noise filtering | Identify real behavior changes without timestamp/ID noise |
| Phase 4 | 10–11 | Privacy and retention | Make recording safe enough for real trial projects |
| Phase 5 | 12–13 | Findings and reports | Convert request-level differences into actionable issues |
| Phase 6 | 14–15 | CI integration | Automatically flag regressions in pull requests |
| Phase 7 | 16–17 | Reliability or write-replay spike | Strengthen V1 or validate carefully isolated writes |
| Phase 8 | 18 | Real-project trials | Validate installation and usefulness with three projects |
| Phase 9 | 19–20 | Release | Benchmark, document, and publish the core product |

Every phase follows the same loop:

1. Define the phase acceptance test.
2. Implement the smallest vertical slice.
3. Add unit, integration, and security tests where relevant.
4. Demo the result from a clean checkout.
5. Review the exit gate before starting the next phase.

Do not begin the next phase if the current phase still has a release-blocking safety or correctness failure.

### Weeks 1–2 — Validate the wedge

**Phase 0: Discovery and validation**

**Outcomes**

- Run GoReplay and Diffy against a sample app.
- Interview 10 developers or small teams using the questions from the PDF.
- Build the demo Go HTTP app with Postgres.
- Write five deliberate bugs and define expected detection behavior.
- State the product gap in one sentence.

**Deliverables**

- Competitor/setup comparison notes.
- Interview notes with recurring pain, objections, and willingness to record traffic.
- Running demo app.
- `BUGS.md` with reproducible bug IDs.
- Initial architecture decision record.

**Exit criteria**

- At least one clear wedge is supported by observed setup or reporting pain.
- Demo app runs from a clean checkout.

### Weeks 3–4 — Capture and recording store

**Phase 1: Capture and storage**

**Outcomes**

- Go reverse proxy captures eligible GET requests.
- Sampling, allow/deny filters, bounded queue, and fail-open behavior work.
- Redaction is applied before persistence.
- Metadata and compressed bodies are retrievable.

**Deliverables**

- Installable capture package.
- Postgres migrations.
- Local recording CLI command.
- Capture integration tests.

**Exit criteria**

- 1,000 demo requests recorded.
- Capture remains responsive when storage is slow or unavailable.
- A storage failure does not break the application request path.

### Weeks 5–6 — Safe replay foundation

**Phase 2: Replay infrastructure**

**Outcomes**

- Old and candidate versions run in Compose.
- A recording can be replayed with one command.
- Replay has timeouts, bounded concurrency, deterministic run metadata, and network isolation.

**Deliverables**

- `traffic-replay run ...` command.
- Compose examples for old/candidate/demo dependencies.
- Replay result schema.
- Tests for timeouts, non-2xx responses, malformed recordings, and blocked outbound calls.

**Exit criteria**

- One complete end-to-end replay works from a clean checkout.
- No request can reach an external network in the default Compose setup.

### Weeks 7–9 — Diffing and signal quality

**Phase 3: Diffing and noise filtering**

**Outcomes**

- Baseline A/B noise detection works.
- JSON structural diffs work.
- Status and latency checks are reported.
- Planted bugs are detected while unchanged behavior stays quiet.

**Deliverables**

- Versioned diff contract.
- Human-readable and machine-readable reports.
- Fixtures for timestamps, IDs, ordering, missing keys, type changes, and status changes.
- Regression test matrix.

**Exit criteria**

- Five initial bugs are caught with useful paths and values.
- Noise-only changes are not reported as regressions.

### Weeks 10–11 — Redaction and retention

**Phase 4: Privacy and retention**

**Outcomes**

- Built-in redaction for emails, phones, tokens, authorization headers, cookies, and custom paths.
- Retention and deletion work.
- Redaction is tested in every persistence and error path.

**Deliverables**

- Redaction policy configuration.
- Redaction preview command.
- Security test corpus.
- Retention job or command.

**Exit criteria**

- No planted test secrets appear in stored data or reports.
- Users can verify what will be stored before enabling capture.

### Weeks 12–13 — Grouping and CLI report

**Phase 5: Findings and reports**

**Outcomes**

- Similar request failures are grouped by endpoint, diff path, status transition, and likely shared cause.
- CLI shows summary first and details on demand.
- CI-friendly exit codes and JSON output exist.

**Deliverables**

- Grouping heuristics with deterministic IDs.
- Markdown, terminal, and JSON output.
- Example report for 100 affected requests.

**Exit criteria**

- 100 failures caused by one planted bug appear as one actionable issue plus examples.
- CLI output clearly distinguishes regression, noise-only, replay-error, and inconclusive.

### Weeks 14–15 — GitHub Action and pull-request feedback

**Phase 6: CI integration**

**Outcomes**

- A repository can run capture/replay or consume an artifact in CI.
- The Action posts or updates one pull-request comment.
- Thresholds can fail a pull request.

**Deliverables**

- Versioned Action.
- Minimal permissions documentation.
- Comment format with summary, top groups, links/artifact instructions, and rerun guidance.
- CI integration fixture repository.

**Exit criteria**

- A deliberately bad pull request is flagged automatically.
- Re-running a workflow updates the existing comment rather than creating noise.

### Weeks 16–17 — Write replay spike, only if core is stable

**Phase 7: Reliability hardening or write-replay spike**

The PDF includes write requests here, but this is the first scope item to defer. Do not compromise V1 safety to complete it.

**Decision gate before starting**

- V1 safety tests pass.
- Core success metrics are measurable.
- At least one trial user asks for write support.

**If approved**

- Define supported write subset and explicit confirmation UX.
- Create and restore disposable database snapshots.
- Reset state before every version replay.
- Block all real external side effects.
- Demonstrate repeated runs produce the same result.

**If not approved**

- Use these two weeks for reliability, dashboard basics, installation, and security review.

### Week 18 — Trial with three real projects

**Phase 8: Real-project validation**

**Outcomes**

- Three projects install the tool and run one replay.
- Record setup time, failures, questions, and whether the result changed a release decision.

**Exit criteria**

- Each project completes one replay.
- Feedback is mapped to a prioritized issue list.

### Week 19 — Benchmark and hardening

**Phase 9A: Benchmark and release hardening**

**Outcomes**

- Complete results table for detection, false alarms, latency, throughput, and setup time.
- Fix release-blocking defects.
- Document known limits.

**Exit criteria**

- Planted bugs caught: at least 90% where traffic reaches them.
- False alarms: under 2% of requests in the agreed validation set.
- Capture overhead: under 5 ms p95 in the benchmark setup.
- Setup: under 15 minutes for a new HTTP API project.

### Week 20 — Public release

**Phase 9B: Documentation and public release**

**Outcomes**

- README quickstart, threat model, configuration reference, troubleshooting, demo video, and release notes.
- Public core release.
- Startup test for hosted history/team features.

**Exit criteria**

- A new user follows the README without personal assistance.
- Feedback collection and issue templates are ready.
- Continue the hosted direction only if at least 3 of 10 teams install and use it again without a reminder.

## 9. Initial backlog

### Must have before first end-to-end demo

- [ ] Create Go module and CI skeleton.
- [ ] Create demo Go HTTP app with deterministic seed data.
- [ ] Add five deliberate bugs with a bug manifest.
- [ ] Add Postgres Compose service and migrations.
- [ ] Implement capture middleware for GET requests.
- [ ] Implement redaction before queue/storage.
- [ ] Implement compressed payload storage.
- [ ] Implement replay command for old and candidate containers.
- [ ] Block outbound network in replay Compose.
- [ ] Implement status and JSON body diff.
- [ ] Add baseline A/B noise filtering.
- [ ] Add a terminal summary and JSON report.

### Must have before release candidate

- [ ] Built-in and custom redaction rules.
- [ ] Retention and deletion.
- [ ] Grouped findings.
- [ ] GitHub Action and PR comment.
- [ ] Dashboard read-only run browser.
- [ ] Security, integration, performance, and clean-install tests.
- [ ] Three-project trial.
- [ ] Benchmark results and release documentation.

### Explicitly defer unless evidence demands it

- [ ] Write replay.
- [ ] Node.js support.
- [ ] Hosted SaaS.
- [ ] WebSockets, gRPC, load testing.
- [ ] Advanced array matching and global learned noise rules.

## 10. Testing strategy

### Unit tests

- Redaction patterns and custom paths.
- Request eligibility and sampling.
- JSON path diffing.
- Noise-path detection.
- Grouping keys.
- CLI exit codes and serialization.

### Integration tests

- Go proxy to Postgres/files.
- Old/candidate Compose replay.
- Mocked external dependency behavior.
- GitHub report generation.
- Retention and deletion.

### Security tests

- Secrets in query strings, headers, JSON, and logs.
- Outbound network attempts.
- Malicious or oversized payloads.
- Path traversal in body references.
- Invalid recording/schema versions.
- Least-privilege GitHub token behavior.

### Performance tests

- Capture p50/p95/p99 overhead.
- Queue saturation and dropped-sample behavior.
- Replay concurrency and memory use.
- Large JSON response diffing.
- 1,000-request recording and replay.

## 11. Operational decisions to make early

1. **Body storage:** local compressed files for V1, with a storage interface so object storage can be added later.
2. **Schema migration:** use a migration tool and include `schema_version` in serialized payloads.
3. **Sampling default:** start conservative and make the rate explicit in startup logs.
4. **Fail-open semantics:** application traffic continues when capture persistence fails; emit a metric and bounded warning.
5. **Replay concurrency:** default low and configurable; correctness matters more than speed.
6. **Dashboard scope:** read-only and secondary to CLI/Action.
7. **Action input:** prefer a prebuilt recording artifact in CI before attempting complex production-to-CI capture orchestration.

## 12. Weekly working rhythm

- Monday: choose one demo outcome and define its acceptance test.
- During the week: implement in small vertical slices; keep a short decision log.
- End of week: run the demo from a clean environment and record metrics.
- Friday: update the backlog, risks, and next decision gate.

Track these every week: hours spent, end-to-end demo status, open release blockers, test count, p95 capture overhead when available, and one user-learning item.

## 13. First seven days

### Day 1 — Repository and baseline

- Initialize the repository and Go module.
- Add formatting, linting, type checking, and test commands.
- Add a minimal README with the product promise and V1 boundaries.

### Day 2 — Demo application

- Add a Go HTTP app with Postgres.
- Add deterministic seed data and `/health`.
- Add five bugs: changed status, missing field, changed type/value, latency regression, and a timestamp-only change.

### Day 3 — Existing-tool trial

- Run GoReplay and Diffy against the demo.
- Record setup friction, output usefulness, and missing capabilities.

### Day 4 — Capture design spike

- Implement a Go reverse proxy that measures request timing.
- Decide the capture event schema and queue behavior.
- Write the first redaction tests before persistence exists.

### Day 5 — Storage slice

- Add Postgres migrations and a compressed local-body store.
- Persist one redacted GET request end to end.

### Day 6 — First replay slice

- Run the demo as old and candidate services.
- Replay one recorded request to both.
- Save status, latency, headers, and body results.

### Day 7 — Review and decision

- Demo capture → storage → replay → basic diff.
- Write the one-sentence gap statement.
- Decide whether the next two weeks should continue unchanged or adjust the wedge based on interviews and tool trials.

## 14. Risk register and responses

| Risk | Trigger | Response |
|---|---|---|
| Real side effects during replay | Any external connection attempt | Default-deny network, mocks, integration test |
| Sensitive data stored | Secret appears in fixture/storage | Redact in middleware before queue; block release |
| Baseline is unstable | Old A/B differs too broadly | Mark inconclusive; improve deterministic test environment |
| Capture harms app | p95 overhead or errors exceed target | Reduce sample rate, bound queue, fail open, profile |
| False alarms erode trust | Validation false alarms exceed 2% | Improve normalization/grouping; do not hide differences silently |
| Project expands | Write/Node/dashboard blocks core | Defer explicitly using scope gates |
| Replay is hard to install | Trial setup exceeds 15 minutes | Simplify Compose/CLI and add diagnostics |
| Storage grows unexpectedly | Retention or body volume exceeds plan | Enforce expiry, compression, quotas, and deletion |

## 15. Definition of done for any feature

A feature is done only when:

- Its user-visible behavior is documented.
- It has unit tests and, where relevant, an integration test.
- Failure behavior and timeout behavior are defined.
- Logs and reports do not expose unredacted data.
- It works from a clean checkout or has a documented prerequisite.
- The demo or acceptance test for its roadmap block passes.
- Any scope or security tradeoff is recorded in the decision log.

