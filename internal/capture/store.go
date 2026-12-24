package capture

import (
	"compress/gzip"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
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
