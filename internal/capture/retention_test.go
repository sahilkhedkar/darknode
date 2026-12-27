package capture

import (
	"testing"
	"time"
)

func TestFileStoreRetentionDryRunAndDelete(t *testing.T) {
	store, err := NewFileStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	old := Record{ID: "old", Method: "GET", Path: "/old", ResponseBody: "old", CapturedAt: time.Now().Add(-48 * time.Hour), SchemaVersion: 1}
	newRecord := Record{ID: "new", Method: "GET", Path: "/new", ResponseBody: "new", CapturedAt: time.Now(), SchemaVersion: 1}
	old.BodyRef = store.BodyRef(old.ID)
	newRecord.BodyRef = store.BodyRef(newRecord.ID)
	if err := store.Save(old); err != nil {
		t.Fatal(err)
	}
	if err := store.Save(newRecord); err != nil {
		t.Fatal(err)
	}
	cutoff := time.Now().Add(-24 * time.Hour)
	count, err := store.DeleteOlderThan(cutoff, true)
	if err != nil || count != 1 {
		t.Fatalf("unexpected dry-run result count=%d err=%v", count, err)
	}
	if _, err := store.LoadBody(old); err != nil {
		t.Fatalf("dry-run removed old record: %v", err)
	}
	count, err = store.DeleteOlderThan(cutoff, false)
	if err != nil || count != 1 {
		t.Fatalf("unexpected delete result count=%d err=%v", count, err)
	}
	if _, err := store.LoadAll(); err != nil {
		t.Fatal(err)
	}
}
