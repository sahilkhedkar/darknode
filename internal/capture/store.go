package capture

import (
	"compress/gzip"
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

	bodyPath := filepath.Join(dir, "response.json.gz")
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

func newRecordID(now time.Time, sequence uint64) string {
	return fmt.Sprintf("%s-%06d", now.UTC().Format("20060102T150405.000000000Z"), sequence)
}
