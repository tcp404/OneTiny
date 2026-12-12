package main

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestArchiveZipCreatesSingleFileArchive(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "OneTiny.exe")
	output := filepath.Join(dir, "onetiny-gui-windows-x64.zip")
	if err := os.WriteFile(input, []byte("binary"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := ArchiveZip(input, output, "OneTiny.exe"); err != nil {
		t.Fatal(err)
	}

	reader, err := zip.OpenReader(output)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()

	if len(reader.File) != 1 {
		t.Fatalf("archive contains %d files, want 1", len(reader.File))
	}
	if reader.File[0].Name != "OneTiny.exe" {
		t.Fatalf("archive entry = %q", reader.File[0].Name)
	}
}

func TestWriteChecksumsUsesSortedZipNames(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "b.zip"), "second")
	writeTestFile(t, filepath.Join(dir, "a.zip"), "first")
	writeTestFile(t, filepath.Join(dir, "ignore.txt"), "not included")

	output := filepath.Join(dir, "onetiny-checksums.txt")
	if err := WriteChecksums(dir, output); err != nil {
		t.Fatal(err)
	}

	firstHash := sha256.Sum256([]byte("first"))
	secondHash := sha256.Sum256([]byte("second"))
	want := hex.EncodeToString(firstHash[:]) + "  a.zip\n" +
		hex.EncodeToString(secondHash[:]) + "  b.zip\n"

	got, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Fatalf("checksum file = %q, want %q", string(got), want)
	}
}

func TestWriteChecksumsMillionA(t *testing.T) {
	dir := t.TempDir()
	// SHA-256's published million-'a' test vector spans many read buffers.
	writeTestFile(t, filepath.Join(dir, "large.zip"), strings.Repeat("a", 1_000_000))
	manifest := filepath.Join(dir, "checksums.txt")
	if err := WriteChecksums(dir, manifest); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(manifest)
	if err != nil {
		t.Fatal(err)
	}
	const want = "cdc76e5c9914fb9281a1c7e284d73e67f1809a48a497200e046d39ccc7112cd0  large.zip\n"
	if string(got) != want {
		t.Fatalf("manifest = %q, want %q", got, want)
	}
}

func BenchmarkWriteChecksums(b *testing.B) {
	for _, mib := range []int64{1, 32} {
		b.Run(fmt.Sprintf("%dMiB", mib), func(b *testing.B) {
			dir := b.TempDir()
			name := filepath.Join(dir, "artifact.zip")
			if err := os.WriteFile(name, nil, 0o600); err != nil {
				b.Fatal(err)
			}
			size := mib << 20
			if err := os.Truncate(name, size); err != nil {
				b.Fatal(err)
			}
			manifest := filepath.Join(dir, "checksums.txt")
			b.ReportAllocs()
			b.SetBytes(size)
			for b.Loop() {
				if err := WriteChecksums(dir, manifest); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func writeTestFile(t *testing.T, path string, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
