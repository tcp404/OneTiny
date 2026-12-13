package gui

import (
	"strconv"
	"testing"
	"time"

	"github.com/tcp404/OneTiny/internal/accesslog"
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
	}{{"访问记录", "104", 100}, {"更早一页", "4", 5}, {"确定", "104", 100}} {
		if err := ui.Click(step.button); err != nil {
			t.Fatal(err)
		}
		rows := p.logResults.Entries
		if len(rows) != step.size || rows[0].Path != step.first {
			t.Fatalf("%s: %d rows", step.button, len(rows))
		}
	}
}

func TestLogRowExpandsAndFiltersByEvent(t *testing.T) {
	p, tt := testPanel(t)
	l := accesslog.New(p.status.AccessLogPath)
	now := time.Now()
	for _, e := range []accesslog.Event{
		{Time: now.Add(-2 * time.Minute), Kind: "action", Event: "download", Result: "success", ClientIP: "192.168.1.9", Method: "GET", Path: "/file/项目简报.pdf", Status: 206, RequestID: "req-2"},
		{Time: now.Add(-time.Minute), Kind: "action", Event: "login", Result: "failure", ClientIP: "192.168.1.8", Method: "POST", Path: "/login", Status: 200, RequestID: "req-1"},
	} {
		if err := l.Write(e); err != nil {
			t.Fatal(err)
		}
	}
	if err := tt.Click("访问记录"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("项目简报.pdf") || !tt.HasText("登录") {
		t.Fatal(tt.Texts())
	}
	if err := tt.Click("/login"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("请求 ID") || !tt.HasText("req-1") {
		t.Fatal(tt.Texts())
	}
	p.event = "登录"
	p.refreshLogs()
	if len(p.logResults.Entries) != 1 || p.logResults.Entries[0].Event != "login" {
		t.Fatalf("event filter: %+v", p.logResults.Entries)
	}
	p.event = "全部"
	p.refreshLogs()
	if len(p.logResults.Entries) != 2 {
		t.Fatalf("reset filter: %+v", p.logResults.Entries)
	}
}

func TestSettingsModalSavesConfig(t *testing.T) {
	p, tt := testPanel(t)
	if err := tt.Click("端口 " + p.port); err != nil {
		t.Fatal(err)
	}
	if !p.settingsOpen || !tt.HasText("共享设置") {
		t.Fatal(tt.Texts())
	}
	p.items = "321"
	if err := tt.Click("保存"); err != nil {
		t.Fatal(err)
	}
	if p.settingsOpen || p.status.Config.ScratchMaxItems != 321 {
		t.Fatalf("settings not saved: %+v", p.status.Config)
	}
}

func TestTimePickerOpensAndCommits(t *testing.T) {
	p, tt := testPanel(t)
	if err := tt.Click("访问记录"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("选择时间"); err != nil {
		t.Fatal(err)
	}
	if !p.sinceOpen {
		t.Fatal("time picker did not open")
	}
	if err := tt.Click("完成"); err != nil {
		t.Fatal(err)
	}
	if p.sinceOpen || p.since == "" {
		t.Fatalf("time picker did not commit: %q open=%v", p.since, p.sinceOpen)
	}
	if _, err := time.ParseInLocation("2006-01-02 15:04", p.since, time.Local); err != nil {
		t.Fatalf("committed time %q: %v", p.since, err)
	}
}
