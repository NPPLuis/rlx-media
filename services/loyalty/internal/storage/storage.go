// Package storage keeps the images of the cards on the local disk. Files are
// named by a UUID the service generates, never by the name the client sent, so
// a filename can never reach the file system.
package storage

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/google/uuid"
)

// ErrNotFound means no file has the key.
var ErrNotFound = errors.New("file not found")

// Files stores files in one directory.
type Files struct {
	dir string
}

// New prepares dir and checks that the service can write to it.
func New(dir string) (*Files, error) {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, fmt.Errorf("prepare storage directory: %w", err)
	}
	probe, err := os.CreateTemp(dir, ".probe-*")
	if err != nil {
		return nil, fmt.Errorf("storage directory is not writable: %w", err)
	}
	probe.Close()
	os.Remove(probe.Name())
	return &Files{dir: dir}, nil
}

// Save writes data to a new file and returns its key. Nothing is left behind
// on failure.
func (f *Files) Save(data []byte) (string, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp(f.dir, ".upload-*")
	if err != nil {
		return "", err
	}
	_, err = tmp.Write(data)
	err = errors.Join(err, tmp.Close())
	if err == nil {
		// A file gets its name only once it is whole.
		err = os.Rename(tmp.Name(), filepath.Join(f.dir, id.String()))
	}
	if err != nil {
		os.Remove(tmp.Name())
		return "", err
	}
	return id.String(), nil
}

// Read returns the content of the file stored under key.
func (f *Files) Read(key string) ([]byte, error) {
	path, err := f.path(key)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrNotFound
	}
	return data, err
}

// Remove deletes the files. It is called after the database change that
// dropped them has committed, so a failure only leaves an orphan file, which
// is logged.
func (f *Files) Remove(keys ...string) {
	for _, key := range keys {
		path, err := f.path(key)
		if err != nil {
			continue
		}
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			slog.Warn("could not remove a stored file", "key", key, "error", err)
		}
	}
}

// path accepts only keys this package generated.
func (f *Files) path(key string) (string, error) {
	if _, err := uuid.Parse(key); err != nil {
		return "", ErrNotFound
	}
	return filepath.Join(f.dir, key), nil
}
