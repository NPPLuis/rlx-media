// Package storage keeps the files of the jobs on local disk, one file per
// job named by the job's ID: the generated results in one directory and the
// files handed over to be transcribed in another.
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

var (
	// ErrTooLarge means a file was larger than the limit.
	ErrTooLarge = errors.New("the file is larger than the limit")
	// ErrEmpty means a file had no content.
	ErrEmpty = errors.New("the file is empty")
)

// Results is the directory of the generated files.
type Results struct {
	dir string
}

// New uses dir, creating it when missing.
func New(dir string) (*Results, error) {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, fmt.Errorf("result directory %q: %w", dir, err)
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	return &Results{dir: abs}, nil
}

// Path is where the job's result is kept.
func (s *Results) Path(id uuid.UUID) string {
	return filepath.Join(s.dir, id.String())
}

// Write stores the job's result read from r, at most limit bytes, and
// returns its size. The file appears whole or not at all.
func (s *Results) Write(id uuid.UUID, r io.Reader, limit int64) (int64, error) {
	tmp, err := os.CreateTemp(s.dir, ".result-*")
	if err != nil {
		return 0, err
	}
	defer os.Remove(tmp.Name())
	// One byte past the limit is enough to tell a larger file.
	n, err := io.Copy(tmp, io.LimitReader(r, limit+1))
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return 0, err
	}
	if n > limit {
		return 0, ErrTooLarge
	}
	if n == 0 {
		return 0, ErrEmpty
	}
	return n, os.Rename(tmp.Name(), s.Path(id))
}

// Remove deletes the job's result. A missing one is not an error.
func (s *Results) Remove(id uuid.UUID) error {
	err := os.Remove(s.Path(id))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

// Older returns the IDs of the results last changed before the given time.
// Other entries, such as unfinished writes, are ignored.
func (s *Results) Older(before time.Time) ([]uuid.UUID, error) {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return nil, err
	}
	var ids []uuid.UUID
	for _, e := range entries {
		id, err := uuid.Parse(e.Name())
		if err != nil || e.IsDir() {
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
