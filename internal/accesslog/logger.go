package accesslog

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	maxLogLineBytes = 1 << 20
	historyFiles    = 4
	EventAccess     = "access"
	EventDownload   = "download"
	EventUpload     = "upload"
	EventLogin      = "login"
	EventReject     = "reject"
	EventError      = "error"
	ResultSuccess   = "success"
	ResultFailure   = "failure"
	ResultReject    = "reject"
)

type Event struct {
	Time      time.Time `json:"time"`
	ClientIP  string    `json:"client_ip"`
	Method    string    `json:"method"`
	Event     string    `json:"event"`
	Path      string    `json:"path"`
	Status    int       `json:"status"`
	Result    string    `json:"result"`
	Kind      string    `json:"kind,omitempty"`
	RequestID string    `json:"request_id,omitempty"`
}

type Filter struct {
	Event        string
	Since, Until time.Time
}

type Logger struct {
	path        string
	volumeBytes int64
	healthMu    sync.Mutex
	dropped     uint64
	lastWarning time.Time
}

func DefaultPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "./access.log"
	}
	return filepath.Join(dir, "tiny", "access.log")
}
func New(path string) *Logger  { return &Logger{path: path, volumeBytes: 10 << 20} }
func (l *Logger) Path() string { return l.path }
func (l *Logger) Dropped() uint64 {
	l.healthMu.Lock()
	defer l.healthMu.Unlock()
	return l.dropped
}

// Record is best-effort: a failed audit write must not break a response.
func (l *Logger) Record(e Event) {
	if err := l.Write(e); err != nil {
		l.healthMu.Lock()
		l.dropped++
		count := l.dropped
		warn := time.Since(l.lastWarning) >= time.Minute
		if warn {
			l.lastWarning = time.Now()
		}
		l.healthMu.Unlock()
		if warn {
			log.Printf("访问日志写入失败（本进程累计 %d 条）：%v", count, err)
		}
	}
}
func (l *Logger) volume(i int) string {
	if i == 0 {
		return l.path
	}
	return l.path + "." + strconv.Itoa(i)
}

// The lock file is never rotated or removed. Closing the descriptor releases
// the OS lock, including when the writing process exits unexpectedly.
func (l *Logger) locked(fn func() error) error {
	if err := os.MkdirAll(filepath.Dir(l.path), 0700); err != nil {
		return err
	}
	f, err := os.OpenFile(l.path+".lock", os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer f.Close()
	if err = lockFile(f); err != nil {
		return err
	}
	return fn()
}
func (l *Logger) Write(event Event) error {
	if event.Time.IsZero() {
		event.Time = time.Now()
	}
	line, err := json.Marshal(event)
	if err != nil {
		return err
	}
	line = append(line, '\n')
	if len(line) > maxLogLineBytes {
		return errors.New("访问日志记录过长")
	}
	return l.locked(func() error {
		info, err := os.Stat(l.path)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		if err == nil && info.Size() > 0 && info.Size()+int64(len(line)) > l.volumeBytes {
			for i := historyFiles; i > 0; i-- {
				if err := os.Rename(l.volume(i-1), l.volume(i)); err != nil && !errors.Is(err, os.ErrNotExist) {
					return fmt.Errorf("轮转访问日志: %w", err)
				}
			}
		}
		f, err := os.OpenFile(l.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
		if err != nil {
			return err
		}
		_, err = f.Write(line)
		return errors.Join(err, f.Close())
	})
}
func (l *Logger) Clear() error {
	return l.locked(func() error {
		for i := historyFiles; i >= 0; i-- {
			if err := os.Remove(l.volume(i)); err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
		}
		return nil
	})
}

// Protect even future volume names, aliases of the parent, and existing hard links.
func (l *Logger) Protects(path string) (bool, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return false, err
	}
	src, err := filepath.Abs(l.path)
	if err != nil {
		return false, err
	}
	target, err := os.Stat(abs)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return false, err
	}
	parent, _ := os.Stat(filepath.Dir(abs))
	srcParent, _ := os.Stat(filepath.Dir(src))
	sameDir := filepath.Dir(abs) == filepath.Dir(src) || (parent != nil && srcParent != nil && os.SameFile(parent, srcParent))
	names := []string{l.path + ".lock"}
	for i := 0; i <= historyFiles; i++ {
		names = append(names, l.volume(i))
	}
	for _, p := range names {
		if sameDir && strings.EqualFold(filepath.Base(abs), filepath.Base(p)) {
			return true, nil
		}
		if target != nil {
			st, err := os.Stat(p)
			if err != nil && !errors.Is(err, os.ErrNotExist) {
				return false, err
			}
			if st != nil && os.SameFile(st, target) {
				return true, nil
			}
		}
	}
	return false, nil
}
