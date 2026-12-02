// Package storage keeps the files of the exports on local disk: the source
// files handed over for a render and the rendered video. Each export has a
// directory named by its ID.
package storage

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
)

// ErrSize means a source file did not have the size it was announced with.
var ErrSize = errors.New("the file is not the announced size")

// OutputName is the rendered video's file name inside an export's directory.
const OutputName = "output.mp4"

// Exports is the directory of the exports.
type Exports struct {
	dir string
}

// New uses dir, creating it when missing.
func New(dir string) (*Exports, error) {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, fmt.Errorf("export directory %q: %w", dir, err)
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	return &Exports{dir: abs}, nil
}

// Dir is the export's directory, where FFmpeg runs.
func (s *Exports) Dir(id uuid.UUID) string {
	return filepath.Join(s.dir, id.String())
}

// SourceName is a source file's path relative to the export's directory.
func SourceName(resourceID uuid.UUID) string {
	return filepath.Join("sources", resourceID.String())
}

// OutputPath is where the rendered video is written.
func (s *Exports) OutputPath(id uuid.UUID) string {
	return filepath.Join(s.Dir(id), OutputName)
}

// WriteSource stores a source file read from r, which must hold exactly size
// bytes. The file appears whole or not at all.
func (s *Exports) WriteSource(id, resourceID uuid.UUID, r io.Reader, size int64) error {
	dir := filepath.Join(s.Dir(id), "sources")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".upload-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	// One byte past size is enough to tell a larger file.
	n, err := io.Copy(tmp, io.LimitReader(r, size+1))
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if n != size {
		return ErrSize
	}
	return os.Rename(tmp.Name(), filepath.Join(s.Dir(id), SourceName(resourceID)))
}

// RemoveSources deletes the export's source files once they are not needed.
func (s *Exports) RemoveSources(id uuid.UUID) error {
	return os.RemoveAll(filepath.Join(s.Dir(id), "sources"))
}

// Remove deletes everything of the export.
func (s *Exports) Remove(id uuid.UUID) error {
	return os.RemoveAll(s.Dir(id))
}

// Older returns the IDs of the export directories last changed before the
// given time. Other entries are ignored.
func (s *Exports) Older(before time.Time) ([]uuid.UUID, error) {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return nil, err
	}
	var ids []uuid.UUID
	for _, e := range entries {
		id, err := uuid.Parse(e.Name())
		if err != nil || !e.IsDir() {
			continue
		}
		info, err := e.Info()
		if err != nil || !info.ModTime().Before(before) {
			continue
		}
		ids = append(ids, id)
	}
	return ids, nil
}
