package gui

import (
	"github.com/tcp404/OneTiny/internal/accesslog"
	"strconv"
	"testing"
)

func TestLogPageLoadsOlderAndRefreshes(t *testing.T) {
	p, ui := testPanel(t)
	l := accesslog.New(p.status.AccessLogPath)
	for i := range 105 {
		if err := l.Write(accesslog.Event{Path: strconv.Itoa(i)}); err != nil {
			t.Fatal(err)
		}
	}
	for _, step := range []struct {
		button, first string
		size          int
	}{{"访问日志", "104", 100}, {"更早一页", "4", 5}, {"筛选 / 刷新", "104", 100}} {
		if err := ui.Click(step.button); err != nil {
			t.Fatal(err)
		}
		rows := p.logResults.Entries
		if len(rows) != step.size || rows[0].Path != step.first {
			t.Fatalf("%s: %d rows", step.button, len(rows))
		}
	}
}
