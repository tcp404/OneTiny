package gui

import (
	"github.com/egoist/mygo/ui"
	"strconv"
	"testing"
)

func testPanel(t *testing.T) (*panel, *ui.Tester) {
	t.Helper()
	p, err := newPanel(NewService(newTestAppService(t), &recordingDialogs{}))
	if err != nil {
		t.Fatal(err)
	}
	p.launch = func(work func() func()) { work()() }
	t.Cleanup(p.service.shutdown)
	return p, ui.NewTester(p.view, 960, 680)
}
func TestNativePanelSharesAndNavigates(t *testing.T) {
	p, tt := testPanel(t)
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	click("启动共享")
	if !p.status.Running || !tt.HasText(p.status.Address) {
		t.Fatal("missing running address")
	}
	click("复制地址")
	if tt.Clipboard() != p.status.Address {
		t.Fatal("clipboard does not contain address")
	}
	click("停止共享")
	click("访问权限")
	click("切换登录保护")
	if !p.editing || p.status.Config.IsSecure {
		t.Fatal("protection must wait for credentials")
	}
	click("取消")
	click("访问记录")
	if !tt.HasText("暂无匹配的访问日志") {
		t.Fatal(tt.Texts())
	}
	click("关于 OneTiny")
	if !tt.HasText("检查更新") {
		t.Fatal(tt.Texts())
	}
}
func TestSingleDirectoryPicker(t *testing.T) {
	p, tt := testPanel(t)
	d := p.service.dialogs.(*recordingDialogs)
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	old := p.status.Config.RootPath
	click("更换目录")
	if d.folderCalls != 0 || !tt.HasText("最近共享") {
		t.Fatal(tt.Texts())
	}
	click("选择其他文件夹")
	if !p.folders || d.folderCalls != 1 || p.status.Config.RootPath != old {
		t.Fatal("cancel changed directory")
	}
	d.directory = t.TempDir()
	click("选择其他文件夹")
	if p.folders || p.status.Config.RootPath != d.directory || len(p.status.RecentRoots) != 0 {
		t.Fatal("failed stopped selection")
	}
	click("启动共享")
	click("更换目录")
	first := d.directory
	d.directory = t.TempDir()
	click("选择其他文件夹")
	click("更换目录")
	click(first)
	if d.folderCalls != 3 || p.folders || p.status.Config.RootPath != first || p.status.RecentRoots[0] != first {
		t.Fatal("history should switch directly", p.status)
	}
}

func TestRunningPortRequiresConfirmation(t *testing.T) {
	p, tt := testPanel(t)
	if err := tt.Click("启动共享"); err != nil {
		t.Fatal(err)
	}
	old := p.status.Config.Port
	next := freeTCPPort(t)
	p.port = strconv.Itoa(next)
	p.saveSettings()
	tt.Frame()
	if err := tt.Click("取消"); err != nil {
		t.Fatal(err)
	}
	st, _ := p.service.GetStatus()
	if st.Config.Port != old || !st.Running {
		t.Fatal("cancel changed running server")
	}
	p.saveSettings()
	tt.Frame()
	if err := tt.Click("保存并重启"); err != nil {
		t.Fatal(err)
	}
	st, _ = p.service.GetStatus()
	if st.Config.Port != next || !st.Running {
		t.Fatalf("confirmed restart: %+v", st)
	}
}
func TestLogFilterDates(t *testing.T) {
	f, err := parseFilter("全部", "", "2026-01-01 12:30")
	if err != nil || f.Event != "" || f.Since != nil || f.Until == nil {
		t.Fatal(f, err)
	}
	for _, since := range []string{"无效", "2026-01-02 12:30"} {
		if _, err := parseFilter("access", since, "2026-01-01 12:30"); err == nil {
			t.Fatal("accepted invalid range", since)
		}
	}
}
