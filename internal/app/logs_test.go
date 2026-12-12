package app

import (
	"bytes"
	"encoding/csv"
	"errors"
	"github.com/tcp404/OneTiny/internal/accesslog"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func TestExportProtectsLogFamilyAndAliases(t *testing.T) {
	s, _, _ := newTestService(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "custom.log")
	s.logger = accesslog.New(path)
	if err := s.logger.Write(accesslog.Event{Path: "original"}); err != nil {
		t.Fatal(err)
	}
	st, err := s.GetStatus()
	if err != nil || st.AccessLogPath != path {
		t.Fatal(st, err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	paths := []string{path, path + ".1", path + ".lock"}
	for name, link := range map[string]func(string, string) error{"hard": os.Link, "sym": os.Symlink} {
		p := filepath.Join(dir, name)
		if err := link(path, p); err == nil {
			paths = append(paths, p)
		}
	}
	for _, p := range paths {
		if err := s.ExportLogs(p, LogFilterDTO{}); !errors.Is(err, ErrInvalidExportPath) {
			t.Fatalf("%s: %v", p, err)
		}
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("changed source", err)
	}
}
func TestExportNotLimitedToGUIPage(t *testing.T) {
	s, _, _ := newTestService(t)
	dir := t.TempDir()
	s.logger = accesslog.New(filepath.Join(dir, "access.log"))
	for i := range 135 {
		if err := s.logger.Write(accesslog.Event{Path: strconv.Itoa(i), Kind: "http", RequestID: "id"}); err != nil {
			t.Fatal(err)
		}
	}
	p := filepath.Join(dir, "report.csv")
	if err := s.ExportLogs(p, LogFilterDTO{}); err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(p)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	rows, err := csv.NewReader(file).ReadAll()
	if err != nil || len(rows) != 136 || rows[1][4] != "0" || rows[135][4] != "134" || rows[135][8] != "id" {
		t.Fatal(len(rows), err)
	}
}
