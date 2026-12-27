# Phase 3 runbook

Start old and candidate services, then run `traffic-replay replay` with recording, old URL, candidate URL, and output flags. Inspect `differences` for regressions and `noise_paths` for baseline volatility.
