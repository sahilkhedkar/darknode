CREATE TABLE IF NOT EXISTS recordings (
    id TEXT PRIMARY KEY,
    method TEXT NOT NULL,
    path TEXT NOT NULL,
    query_text TEXT NOT NULL DEFAULT '',
    request_headers JSONB NOT NULL DEFAULT '{}'::jsonb,
    response_status INTEGER NOT NULL,
    response_headers JSONB NOT NULL DEFAULT '{}'::jsonb,
    response_body_ref TEXT NOT NULL,
    duration_ms DOUBLE PRECISION NOT NULL,
    captured_at TIMESTAMPTZ NOT NULL,
    schema_version INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS recordings_captured_at_idx ON recordings (captured_at);
CREATE INDEX IF NOT EXISTS recordings_path_idx ON recordings (path);
