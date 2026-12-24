package capture

import (
	"context"
	"net/http"
	"os"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func TestPostgresStoreIntegration(t *testing.T) {
	dsn := os.Getenv("POSTGRES_TEST_DSN")
	if dsn == "" {
		t.Skip("set POSTGRES_TEST_DSN to run the Postgres integration test")
	}
	store, err := NewPostgresStore(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	record := Record{
		ID:              "integration-test-record",
		Method:          "GET",
		Path:            "/health",
		ResponseStatus:  http.StatusOK,
		ResponseHeaders: map[string]string{"Content-Type": "application/json"},
		BodyRef:         "integration-test-record/response.json.gz",
		DurationMS:      1.2,
		CapturedAt:      time.Now().UTC(),
		SchemaVersion:   1,
	}
	if err := store.Save(record); err != nil {
		t.Fatal(err)
	}
}
