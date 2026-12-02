// Package storage keeps uploaded files on the local disk. Files are named by
// a UUID the service generates, never by the name the client sent, so a
// filename can never reach the file system.
package storage

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/google/uuid"
)

// HeadSize is how many leading bytes Save returns for content sniffing.
const HeadSize = 4096

var (
	// ErrTooLarge means the content was longer than the limit.
	ErrTooLarge = errors.New("file is too large")
	// ErrNotFound means no file has the key.
	ErrNotFound = errors.New("file not found")
)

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

// Saved describes a file that was written.
type Saved struct {
	Key  string
	Size int64
	// Head holds up to HeadSize leading bytes, for sniffing the type.
	Head []byte
}

// Save writes r to a new file, failing with ErrTooLarge when it holds more
// than limit bytes. Nothing is left behind on failure.
func (f *Files) Save(r io.Reader, limit int64) (*Saved, error) {
	tmp, err := os.CreateTemp(f.dir, ".upload-*")
	if err != nil {
		return nil, err
	}
	keep := false
	defer func() {
		if !keep {
			tmp.Close()
			os.Remove(tmp.Name())
		}
	}()

	head := &headWriter{max: HeadSize}
	n, err := io.Copy(io.MultiWriter(tmp, head), io.LimitReader(r, limit+1))
	if err != nil {
		return nil, err
	}
	if n > limit {
		return nil, ErrTooLarge
	}
	if err := tmp.Close(); err != nil {
		return nil, err
	}

	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	key := id.String()
	if err := os.Rename(tmp.Name(), filepath.Join(f.dir, key)); err != nil {
		return nil, err
	}
	keep = true
	return &Saved{Key: key, Size: n, Head: head.buf}, nil
}

// Open returns the file stored under key.
func (f *Files) Open(key string) (*os.File, error) {
	path, err := f.path(key)
	if err != nil {
		return nil, err
	}
	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrNotFound
	}
	return file, err
}

// Path returns where the file stored under key lives on disk, for tools that
// read it by name.
func (f *Files) Path(key string) (string, error) {
	return f.path(key)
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

type headWriter struct {
	buf []byte
	max int
}

func (h *headWriter) Write(p []byte) (int, error) {
	if room := h.max - len(h.buf); room > 0 {
		h.buf = append(h.buf, p[:min(room, len(p))]...)
	}
	return len(p), nil
}
