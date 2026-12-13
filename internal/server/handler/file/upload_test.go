package file

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type failingReader struct{ sent bool }

func (r *failingReader) Read(p []byte) (int, error) {
	if r.sent {
		return 0, errors.New("read failed")
	}
	r.sent = true
	return copy(p, "partial"), nil
}

func TestPublishUploadKeepsExistingFileWhenCopyFails(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "report.txt")
	if err := os.WriteFile(target, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := publishUpload(&failingReader{}, target); err == nil {
		t.Fatal("publishUpload returned nil error, want copy failure")
	}
	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "old" {
		t.Fatalf("target content = %q, want old file untouched", got)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "report.txt" {
		t.Fatalf("unexpected leftovers after failed upload: %v", entries)
	}
}

func TestPublishUploadReplacesExistingFile(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "report.txt")
	if err := os.WriteFile(target, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := publishUpload(strings.NewReader("new content"), target); err != nil {
		t.Fatalf("publishUpload returned error: %v", err)
	}
	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "new content" {
		t.Fatalf("target content = %q, want replaced content", got)
	}
}

func TestPublishUploadPublishesReadableFile(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "report.txt")

	if err := publishUpload(strings.NewReader("body"), target); err != nil {
		t.Fatalf("publishUpload returned error: %v", err)
	}
	info, err := os.Stat(target)
	if err != nil {
		t.Fatal(err)
	}
	if mode := info.Mode().Perm(); mode&0o444 != 0o444 {
		t.Fatalf("published mode = %v, want readable by other accounts", mode)
	}
}
