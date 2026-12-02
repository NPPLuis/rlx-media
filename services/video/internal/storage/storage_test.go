package storage

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestWriteSource(t *testing.T) {
	s, err := New(filepath.Join(t.TempDir(), "exports"))
	if err != nil {
		t.Fatal(err)
	}
	id, file := uuid.New(), uuid.New()
	path := filepath.Join(s.Dir(id), SourceName(file))
	tests := []struct {
		name string
		body string
		size int64
		want error
	}{
		{"shorter than announced", "abc", 4, ErrSize},
		{"longer than announced", "abcde", 4, ErrSize},
		{"exact", "abcd", 4, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := s.WriteSource(id, file, strings.NewReader(tt.body), tt.size)
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			got, readErr := os.ReadFile(path)
			if tt.want != nil {
				if readErr == nil {
					t.Fatalf("a refused file was kept: %q", got)
				}
				return
			}
			if string(got) != tt.body {
				t.Fatalf("stored %q", got)
			}
		})
	}
	// No temporary files are left behind.
	entries, _ := os.ReadDir(filepath.Dir(path))
	if len(entries) != 1 {
		t.Fatalf("sources dir holds %d entries", len(entries))
	}
	if err := s.RemoveSources(id); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("source still there: %v", err)
	}
}

func TestOlderAndRemove(t *testing.T) {
	root := t.TempDir()
	s, err := New(root)
	if err != nil {
		t.Fatal(err)
	}
	old, fresh := uuid.New(), uuid.New()
	for _, id := range []uuid.UUID{old, fresh} {
		if err := os.MkdirAll(s.Dir(id), 0o750); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(root, "not-an-export"), 0o750); err != nil {
		t.Fatal(err)
	}
	past := time.Now().Add(-time.Hour)
	for _, p := range []string{s.Dir(old), filepath.Join(root, "not-an-export")} {
		if err := os.Chtimes(p, past, past); err != nil {
			t.Fatal(err)
		}
	}
	ids, err := s.Older(time.Now().Add(-time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 1 || ids[0] != old {
		t.Fatalf("older = %v, want [%s]", ids, old)
	}
	if err := s.Remove(old); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(s.Dir(old)); !os.IsNotExist(err) {
		t.Fatalf("export dir still there: %v", err)
	}
	if s.OutputPath(fresh) != filepath.Join(s.Dir(fresh), OutputName) {
		t.Fatal("output path is not in the export's directory")
	}
}
