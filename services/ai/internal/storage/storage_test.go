package storage

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestWrite(t *testing.T) {
	tests := []struct {
		name    string
		content string
		limit   int64
		wantErr error
	}{
		{"within the limit", "hello", 5, nil},
		{"over the limit", "hello!", 5, ErrTooLarge},
		{"empty", "", 5, errors.New("the file is empty")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, err := New(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			id := uuid.New()
			n, err := s.Write(id, strings.NewReader(tt.content), tt.limit)
			if tt.wantErr != nil {
				if err == nil || err.Error() != tt.wantErr.Error() {
					t.Fatalf("err = %v, want %v", err, tt.wantErr)
				}
				if _, statErr := os.Stat(s.Path(id)); !errors.Is(statErr, os.ErrNotExist) {
					t.Fatal("a refused file was kept")
				}
				entries, _ := os.ReadDir(s.dir)
				if len(entries) != 0 {
					t.Fatalf("left behind %d files", len(entries))
				}
				return
			}
			if err != nil || n != int64(len(tt.content)) {
				t.Fatalf("n, err = %d, %v", n, err)
			}
			b, _ := os.ReadFile(s.Path(id))
			if string(b) != tt.content {
				t.Fatalf("stored %q", b)
			}
		})
	}
}

func TestOlderAndRemove(t *testing.T) {
	s, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	old, fresh := uuid.New(), uuid.New()
	for _, id := range []uuid.UUID{old, fresh} {
		if _, err := s.Write(id, strings.NewReader("x"), 10); err != nil {
			t.Fatal(err)
		}
	}
	past := time.Now().Add(-time.Hour)
	if err := os.Chtimes(s.Path(old), past, past); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(s.dir+"/not-a-job", []byte("x"), 0o600)
	ids, err := s.Older(time.Now().Add(-time.Minute))
	if err != nil || len(ids) != 1 || ids[0] != old {
		t.Fatalf("older = %v, %v", ids, err)
	}
	if err := s.Remove(old); err != nil {
		t.Fatal(err)
	}
	if err := s.Remove(old); err != nil {
		t.Fatalf("second remove: %v", err)
	}
}
