# Retention runbook

Preview expired recordings first:

```bash
go run ./cmd/traffic-replay cleanup -recordings ./recordings -retention 30d
```

Apply deletion only after reviewing the count:

```bash
go run ./cmd/traffic-replay cleanup -recordings ./recordings -retention 30d -apply
```

Add `-postgres-dsn` when file recordings and Postgres metadata must expire together.
