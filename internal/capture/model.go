package capture

import "time"

type Record struct {
	ID              string            `json:"id"`
	Method          string            `json:"method"`
	Path            string            `json:"path"`
	Query           string            `json:"query,omitempty"`
	RequestHeaders  map[string]string `json:"request_headers,omitempty"`
	ResponseStatus  int               `json:"response_status"`
	ResponseHeaders map[string]string `json:"response_headers,omitempty"`
	ResponseBody    string            `json:"response_body,omitempty"`
	BodyRef         string            `json:"body_ref,omitempty"`
	BodyTruncated   bool              `json:"body_truncated,omitempty"`
	DurationMS      float64           `json:"duration_ms"`
	CapturedAt      time.Time         `json:"captured_at"`
	SchemaVersion   int               `json:"schema_version"`
}

type Store interface {
	Save(Record) error
}
