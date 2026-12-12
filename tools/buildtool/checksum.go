package main

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/pkg/errors"
)

func WriteChecksums(distDir string, outputPath string) error {
	entries, err := os.ReadDir(distDir)
	if err != nil {
		return err
	}

	var zipNames []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if strings.HasSuffix(entry.Name(), ".zip") {
			zipNames = append(zipNames, entry.Name())
		}
	}
	slices.Sort(zipNames)

	var builder strings.Builder
	for _, name := range zipNames {
		sum, err := fileSHA256(filepath.Join(distDir, name))
		if err != nil {
			return err
		}
		builder.WriteString(sum)
		builder.WriteString("  ")
		builder.WriteString(name)
		builder.WriteByte('\n')
	}

	if err := os.MkdirAll(filepath.Dir(outputPath), 0o755); err != nil {
		return err
	}
	if len(zipNames) == 0 {
		return errors.Errorf("no zip files found in %s", distDir)
	}
	return os.WriteFile(outputPath, []byte(builder.String()), 0o644)
}

func fileSHA256(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", errors.Wrapf(err, "hash %s", path)
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}
