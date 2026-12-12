package app

import (
	"encoding/csv"
	"github.com/tcp404/OneTiny/internal/accesslog"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type LogPage struct {
	Entries []LogEntryDTO
	Next    *accesslog.Cursor
	Dropped uint64
}

func (f LogFilterDTO) filter() accesslog.Filter {
	return accesslog.Filter{Event: f.Event, Since: timeValue(f.Since), Until: timeValue(f.Until)}
}
func (s *Service) GetLogs(f LogFilterDTO, cursor *accesslog.Cursor) (LogPage, error) {
	rows, next, err := s.logger.Page(f.filter(), cursor)
	return LogPage{logEntriesFromEvents(rows), next, s.logger.Dropped()}, err
}
func (s *Service) ClearLogs() error { return s.logger.Clear() }
func (s *Service) ExportLogs(path string, filter LogFilterDTO) error {
	if strings.TrimSpace(path) == "" {
		return ErrInvalidExportPath
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	protected, err := s.logger.Protects(path)
	if err != nil {
		return err
	}
	if protected {
		return ErrInvalidExportPath
	}
	if st, err := os.Stat(path); err == nil && st.IsDir() {
		return ErrInvalidExportPath
	}
	// Write a private sibling then replace the directory entry; never truncate an existing inode.
	tmp, err := os.CreateTemp(filepath.Dir(path), ".onetiny-csv-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	w := csv.NewWriter(tmp)
	err = w.Write([]string{"time", "client_ip", "method", "event", "path", "status", "result", "kind", "request_id"})
	if err == nil {
		err = s.logger.Walk(filter.filter(), func(e accesslog.Event) error {
			return w.Write([]string{e.Time.Format(time.RFC3339), e.ClientIP, e.Method, e.Event, e.Path, strconv.Itoa(e.Status), e.Result, e.Kind, e.RequestID})
		})
	}
	w.Flush()
	closeErr := tmp.Close()
	if err != nil {
		return err
	}
	if w.Error() != nil {
		return w.Error()
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(tmp.Name(), path)
}
