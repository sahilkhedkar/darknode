package capture

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestFileStoreRoundTrip(t *testing.T) {
	store, err := NewFileStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	original := Record{
		ID:             "record-1",
		Method:         "GET",
		Path:           "/health",
		ResponseStatus: 200,
		ResponseBody:   `{"status":"ok"}`,
		CapturedAt:     time.Now().UTC(),
		SchemaVersion:  1,
	}
	if err := store.Save(original); err != nil {
		t.Fatal(err)
	}
	records, err := store.LoadAll()
	if err != nil || len(records) != 1 {
		t.Fatalf("load failed: records=%#v err=%v", records, err)
	}
	body, err := store.LoadBody(records[0])
	if err != nil || body != original.ResponseBody {
		t.Fatalf("body mismatch: %q err=%v", body, err)
	}
}

func TestFileStoreRejectsMalformedMetadata(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "broken"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "broken", "metadata.json"), []byte("not-json"), 0o640); err != nil {
		t.Fatal(err)
	}
	store, err := NewFileStore(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.LoadAll(); err == nil {
		t.Fatal("expected malformed metadata to fail")
	}
}
