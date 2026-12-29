# Reliability policy

Replay defaults to bounded concurrency, per-request timeouts, and a maximum response size. Cancellation must return promptly and never leave replay workers blocked on new jobs.
