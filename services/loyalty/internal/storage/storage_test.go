package storage

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
)

func TestFiles(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "images")
	files, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}
	key, err := files.Save([]byte("a stamp"))
	if err != nil {
		t.Fatal(err)
	}
	if data, err := files.Read(key); err != nil || string(data) != "a stamp" {
		t.Fatalf("read %q, %v", data, err)
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 1 {
		t.Fatalf("the directory holds %v, %v", entries, err)
	}
	files.Remove(key, key, uuid.NewString())
	if _, err := files.Read(key); !errors.Is(err, ErrNotFound) {
		t.Fatalf("a removed file: %v", err)
	}
}

func TestOnlyOwnKeys(t *testing.T) {
	dir := t.TempDir()
	files, err := New(filepath.Join(dir, "images"))
	if err != nil {
		t.Fatal(err)
	}
	secret := filepath.Join(dir, "secret")
	if err := os.WriteFile(secret, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"../secret", secret, "", ".", "secret"} {
		if _, err := files.Read(key); !errors.Is(err, ErrNotFound) {
			t.Errorf("read %q: %v", key, err)
		}
		files.Remove(key)
	}
	if _, err := os.Stat(secret); err != nil {
		t.Fatal(err)
	}
}

func TestNewRefusesADirectoryItCannotUse(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := New(file); err == nil {
		t.Fatal("a file was taken for a directory")
	}
}
