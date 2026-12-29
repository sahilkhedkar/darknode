# Replay isolation policy

Replay services use an internal Docker network, read-only filesystems, dropped capabilities, and `no-new-privileges`. Outbound side effects remain blocked by default.
