package storage

import (
	"errors"
	"io"
	"os"
	"strings"
	"testing"
)

func TestSave(t *testing.T) {
	tests := []struct {
		name    string
		content string
		limit   int64
		wantErr error
	}{
		{"under the limit", "hello", 10, nil},
		{"exactly the limit", "hello", 5, nil},
		{"over the limit", "hello!", 5, ErrTooLarge},
		{"empty", "", 5, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			files, err := New(dir)
			if err != nil {
				t.Fatal(err)
			}
			saved, err := files.Save(strings.NewReader(tt.content), tt.limit)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			entries, _ := os.ReadDir(dir)
			if tt.wantErr != nil {
				if len(entries) != 0 {
					t.Fatalf("left %d files behind", len(entries))
				}
				return
			}
			if saved.Size != int64(len(tt.content)) || string(saved.Head) != tt.content {
				t.Fatalf("saved = %+v", saved)
			}
			f, err := files.Open(saved.Key)
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			b, _ := io.ReadAll(f)
			if string(b) != tt.content {
				t.Fatalf("read back %q", b)
			}
		})
	}
}

func TestOpenRejectsForeignKeys(t *testing.T) {
	files, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"../etc/passwd", "", ".probe"} {
		if _, err := files.Open(key); !errors.Is(err, ErrNotFound) {
			t.Errorf("Open(%q) error = %v, want ErrNotFound", key, err)
		}
	}
}
