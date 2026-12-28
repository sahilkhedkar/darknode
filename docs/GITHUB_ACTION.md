# GitHub Action integration

The workflow at `.github/workflows/traffic-replay.yml` runs replay in CI, uploads the Markdown report, and creates or updates one pull-request comment.

## Repository setup

Configure these repository variables:

- `TRAFFIC_REPLAY_OLD_URL`
- `TRAFFIC_REPLAY_CANDIDATE_URL`

Provide a `traffic-recordings` artifact containing a `recordings/` directory before the replay job runs. The workflow also supports manual `workflow_dispatch` inputs for both URLs and the artifact name.

The replay command uses `-fail-on-difference`, so any grouped regression or replay error fails the job after the report and PR comment are published.

The PR comment contains `<!-- traffic-replay-report -->` as an idempotency marker; subsequent runs update the same comment.
