package accesslog

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestPinnedExportAndClear(t *testing.T) {
	l := New(filepath.Join(t.TempDir(), "access.log"))
	l.volumeBytes = 1
	for i := range 8 {
		if err := l.Write(Event{Path: strconv.Itoa(i)}); err != nil {
			t.Fatal(err)
		}
	}
	var got []string
	err := l.Walk(Filter{}, func(e Event) error {
		if len(got) == 0 {
			if err := l.Clear(); err != nil {
				return err
			}
			if err := l.Write(Event{Path: "new"}); err != nil {
				return err
			}
		}
		got = append(got, e.Path)
		return nil
	})
	if err != nil || strings.Join(got, ",") != "3,4,5,6,7" {
		t.Fatal(got, err)
	}
	rows, err := l.Read(Filter{})
	if err != nil || len(rows) != 1 || rows[0].Path != "new" {
		t.Fatal(rows, err)
	}
}
func TestPageAcrossAppendAndRotation(t *testing.T) {
	l := New(filepath.Join(t.TempDir(), "access.log"))
	l.volumeBytes = 10000
	for i := range 202 {
		if err := l.Write(Event{Path: strconv.Itoa(i)}); err != nil {
			t.Fatal(err)
		}
	}
	cursor := (*Cursor)(nil)
	for page, n := 0, 201; n >= 0; page++ {
		rows, next, err := l.Page(Filter{}, cursor)
		if err != nil || len(rows) == 0 {
			t.Fatal(page, err)
		}
		if page == 0 {
			if len(rows) != 100 {
				t.Fatal(len(rows))
			}
			l.volumeBytes = 1
			if err := l.Write(Event{Path: "new"}); err != nil {
				t.Fatal(err)
			}
		}
		for _, r := range rows {
			if r.Path != strconv.Itoa(n) {
				t.Fatalf("page %d: got %s want %d", page, r.Path, n)
			}
			n--
		}
		if (next == nil) != (n < 0) {
			t.Fatal("wrong continuation")
		}
		cursor = next
	}
}
func TestIndependentProcessesWriteDuringRotation(t *testing.T) {
	if path := os.Getenv("ONETINY_TEST_LOG"); path != "" {
		l := New(path)
		l.volumeBytes = 3500
		for i := range 20 {
			if err := l.Write(Event{Path: fmt.Sprintf("%d/%d", os.Getpid(), i)}); err != nil {
				t.Fatal(err)
			}
		}
		return
	}
	path := filepath.Join(t.TempDir(), "access.log")
	var wg sync.WaitGroup
	for range 3 {
		wg.Go(func() {
			cmd := exec.Command(os.Args[0], "-test.run=^TestIndependentProcessesWriteDuringRotation$")
			cmd.Env = append(os.Environ(), "ONETINY_TEST_LOG="+path)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Errorf("%s: %v", out, err)
			}
		})
	}
	wg.Wait()
	got := map[string]bool{}
	err := New(path).Walk(Filter{}, func(e Event) error { got[e.Path] = true; return nil })
	if err != nil || len(got) != 60 {
		t.Fatal(len(got), err)
	}
}
func TestWriteFaultRateLimitedWithoutStoppingCaller(t *testing.T) {
	path := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	l := New(filepath.Join(path, "access.log"))
	var output bytes.Buffer
	old := log.Writer()
	log.SetOutput(&output)
	t.Cleanup(func() { log.SetOutput(old) })
	for range 3 {
		l.Record(Event{Time: time.Now()})
	}
	if l.Dropped() != 3 || strings.Count(output.String(), "访问日志写入失败") != 1 {
		t.Fatal(l.Dropped(), output.String())
	}
}
