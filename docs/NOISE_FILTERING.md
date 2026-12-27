# Noise filtering policy

The old version is replayed twice. Paths that differ between baseline A and baseline B become volatile for that request. Candidate differences at those paths, including descendants, are ignored.

Noise is scoped per request; it is never promoted to a global ignore rule automatically.
