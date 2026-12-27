package capture

import (
	"compress/gzip"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type FileStore struct {
	root string
}

func NewFileStore(root string) (*FileStore, error) {
	if err := os.MkdirAll(root, 0o750); err != nil {
		return nil, err
	}
	return &FileStore{root: root}, nil
}

func (s *FileStore) Save(record Record) error {
	dir := filepath.Join(s.root, record.ID)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}

	bodyRef := record.BodyRef
	if bodyRef == "" {
		bodyRef = filepath.Join(record.ID, "response.json.gz")
	}
	bodyPath := filepath.Join(s.root, bodyRef)
	bodyFile, err := os.OpenFile(bodyPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o640)
	if err != nil {
		return err
	}
	gzipWriter := gzip.NewWriter(bodyFile)
	if _, err = gzipWriter.Write([]byte(record.ResponseBody)); err != nil {
		_ = bodyFile.Close()
		return err
	}
	if err = gzipWriter.Close(); err != nil {
		_ = bodyFile.Close()
		return err
	}
	if err = bodyFile.Close(); err != nil {
		return err
	}

	record.ResponseBody = ""
	record.BodyRef = bodyRef
	recordPath := filepath.Join(dir, "metadata.json")
	metadata, err := json.MarshalIndent(record, "", "  ")
	if err != nil {
		return err
	}
	metadata = append(metadata, '\n')
	if err = os.WriteFile(recordPath, metadata, 0o640); err != nil {
		return err
	}
	return nil
}

func (s *FileStore) BodyRef(recordID string) string {
	return filepath.Join(recordID, "response.json.gz")
}

func (s *FileStore) LoadAll() ([]Record, error) {
	entries, err := os.ReadDir(s.root)
	if err != nil {
		return nil, err
	}
	records := make([]Record, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		metadataPath := filepath.Join(s.root, entry.Name(), "metadata.json")
		metadata, err := os.ReadFile(metadataPath)
		if err != nil {
			return nil, fmt.Errorf("read recording %s: %w", entry.Name(), err)
		}
		var record Record
		if err := json.Unmarshal(metadata, &record); err != nil {
			return nil, fmt.Errorf("decode recording %s: %w", entry.Name(), err)
		}
		if record.ID == "" || record.Method == "" || record.Path == "" {
			return nil, fmt.Errorf("recording %s has incomplete metadata", entry.Name())
		}
		if record.BodyRef == "" {
			record.BodyRef = s.BodyRef(record.ID)
		}
		records = append(records, record)
	}
	sort.Slice(records, func(i, j int) bool { return records[i].CapturedAt.Before(records[j].CapturedAt) })
	return records, nil
}

func (s *FileStore) LoadBody(record Record) (string, error) {
	cleanRef := filepath.Clean(record.BodyRef)
	fullPath := filepath.Join(s.root, cleanRef)
	rootPath, err := filepath.Abs(s.root)
	if err != nil {
		return "", err
	}
	bodyPath, err := filepath.Abs(fullPath)
	if err != nil {
		return "", err
	}
	if bodyPath != rootPath && !strings.HasPrefix(bodyPath, rootPath+string(os.PathSeparator)) {
		return "", fmt.Errorf("body reference escapes recording root")
	}
	file, err := os.Open(bodyPath)
	if err != nil {
		return "", err
	}
	defer file.Close()
	reader, err := gzip.NewReader(file)
	if err != nil {
		return "", err
	}
	defer reader.Close()
	body, err := io.ReadAll(reader)
	return string(body), err
}

func (s *FileStore) DeleteOlderThan(cutoff time.Time, dryRun bool) (int, error) {
	entries, err := os.ReadDir(s.root)
	if err != nil {
		return 0, err
	}
	deleted := 0
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		metadataPath := filepath.Join(s.root, entry.Name(), "metadata.json")
		metadata, err := os.ReadFile(metadataPath)
		if err != nil {
			return deleted, fmt.Errorf("read recording %s: %w", entry.Name(), err)
		}
		var record Record
		if err := json.Unmarshal(metadata, &record); err != nil {
			return deleted, fmt.Errorf("decode recording %s: %w", entry.Name(), err)
		}
		if record.CapturedAt.IsZero() || !record.CapturedAt.Before(cutoff) {
			continue
		}
		deleted++
		if !dryRun {
			if err := os.RemoveAll(filepath.Join(s.root, entry.Name())); err != nil {
				return deleted, err
			}
		}
	}
	return deleted, nil
}

type PostgresStore struct {
	db *sql.DB
}

func NewPostgresStore(ctx context.Context, dsn string) (*PostgresStore, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}
	if err = db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return &PostgresStore{db: db}, nil
}

func (s *PostgresStore) Save(record Record) error {
	requestHeaders, err := json.Marshal(record.RequestHeaders)
	if err != nil {
		return err
	}
	responseHeaders, err := json.Marshal(record.ResponseHeaders)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(context.Background(), `
		INSERT INTO recordings
		(id, method, path, query_text, request_headers, response_status,
		 response_headers, response_body_ref, duration_ms, captured_at, schema_version)
		VALUES ($1, $2, $3, $4, $5::jsonb, $6, $7::jsonb, $8, $9, $10, $11)
		on conflict (id) do nothing`,
		record.ID, record.Method, record.Path, record.Query, requestHeaders,
		record.ResponseStatus, responseHeaders, record.BodyRef, record.DurationMS,
		record.CapturedAt, record.SchemaVersion)
	return err
}

func (s *PostgresStore) Close() error { return s.db.Close() }

func (s *PostgresStore) DeleteBefore(ctx context.Context, cutoff time.Time, dryRun bool) (int, error) {
	if dryRun {
		var count int
		err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM recordings WHERE captured_at < $1", cutoff).Scan(&count)
		return count, err
	}
	result, err := s.db.ExecContext(ctx, "DELETE FROM recordings WHERE captured_at < $1", cutoff)
	if err != nil {
		return 0, err
	}
	count, err := result.RowsAffected()
	return int(count), err
}

type MultiStore struct {
	file     *FileStore
	metadata *PostgresStore
}

func NewMultiStore(file *FileStore, metadata *PostgresStore) *MultiStore {
	return &MultiStore{file: file, metadata: metadata}
}

func (s *MultiStore) Save(record Record) error {
	if record.BodyRef == "" {
		record.BodyRef = s.file.BodyRef(record.ID)
	}
	if err := s.file.Save(record); err != nil {
		return err
	}
	if s.metadata != nil {
		return s.metadata.Save(record)
	}
	return nil
}

func newRecordID(now time.Time, sequence uint64) string {
	return fmt.Sprintf("%s-%06d", now.UTC().Format("20060102T150405.000000000Z"), sequence)
}
