package gui

import (
	"github.com/egoist/mygo/ui"
	"github.com/tcp404/OneTiny/internal/accesslog"
	"github.com/tcp404/OneTiny/internal/app"
	"strconv"
)

func (p *panel) logPage(c *ui.Context) {
	ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
		ui.Text(c, "事件")
		ui.Select(c, &p.event, []string{"全部", "access", "download", "upload", "login", "reject", "error"}).Width(108)
		ui.Text(c, "从")
		ui.TextInput(c, &p.since).Label("开始时间").Placeholder("YYYY-MM-DD HH:MM").Width(170)
		ui.Text(c, "至")
		ui.TextInput(c, &p.until).Label("结束时间").Placeholder("YYYY-MM-DD HH:MM").Width(170)
	})
	ui.Row(c).Gap(8).Children(func() {
		ui.PrimaryButton(c, "筛选 / 刷新").Disabled(p.busy).OnClick(p.refreshLogs)
		ui.Button(c, "更早一页").Disabled(p.busy || p.logResults.Next == nil).OnClick(func() {
			p.loadLogPage(p.logFilter, p.logResults.Next)
		})
		ui.Button(c, "导出 CSV").Disabled(p.busy).OnClick(p.exportLogs)
		ui.Button(c, "清空日志").Disabled(p.busy).OnClick(func() {
			p.ask("确定清空所有访问日志？此操作不能撤销。", "确认清空", func() {
				p.run(func() func() {
					err := p.service.ClearLogs()
					return func() {
						if err == nil {
							p.logResults = app.LogPage{}
						}
						p.result(err, "已清空日志")
					}
				})
			})
		})
	})
	if p.status.DroppedLogs > 0 {
		ui.Text(c, "本进程未写入日志："+strconv.FormatUint(p.status.DroppedLogs, 10)+" 条")
	}
	if len(p.logResults.Entries) == 0 {
		ui.Text(c, "暂无匹配的访问日志").TextColor(c.Theme().TextMuted)
		return
	}
	cols := []ui.TableColumn{{Title: "时间", Width: 148}, {Title: "客户端 IP", Width: 112}, {Title: "方法", Width: 58}, {Title: "事件", Width: 70}, {Title: "路径"}, {Title: "状态", Width: 52}, {Title: "结果", Width: 80}, {Title: "类别", Width: 56}, {Title: "请求 ID", Width: 130}}
	ui.Table(c, nil, cols, len(p.logResults.Entries), func(i, j int) {
		e := p.logResults.Entries[i]
		values := [...]string{e.Time.Local().Format("2006-01-02 15:04:05"), e.ClientIP, e.Method, e.Event, e.Path, strconv.Itoa(e.Status), e.Result, e.Kind, e.RequestID}
		ui.Text(c, values[j])
	}).Grow(1)
}
func (p *panel) refreshLogs() {
	f, err := parseFilter(p.event, p.since, p.until)
	if err != nil {
		p.result(err, "")
		return
	}
	p.loadLogPage(f, nil)
}
func (p *panel) loadLogPage(f app.LogFilterDTO, cursor *accesslog.Cursor) {
	p.run(func() func() {
		page, err := p.service.GetLogs(f, cursor)
		return func() {
			if err == nil {
				p.logResults = page
				p.logFilter = f
				p.status.DroppedLogs = page.Dropped
			}
			p.result(err, "")
		}
	})
}
func (p *panel) exportLogs() {
	f, err := parseFilter(p.event, p.since, p.until)
	if err != nil {
		p.result(err, "")
		return
	}
	p.run(func() func() {
		path, err := p.service.ExportLogs(f)
		return func() {
			message := ""
			if path != "" {
				message = "日志已导出：" + path
			}
			p.result(err, message)
		}
	})
}

func (p *panel) about(c *ui.Context) {
	u := p.update
	v := u.CurrentVersion
	if v == "" {
		v = "开发版"
	}
	ui.Text(c, "OneTiny · "+v).Bold().FontSize(20)
	ui.Text(c, "配置文件："+p.status.ConfigPath)
	ui.Text(c, "访问日志："+p.status.AccessLogPath)
	ui.Button(c, "打开配置目录").OnClick(func() { p.result(p.service.OpenConfigDir(), "") })
	ui.Text(c, "软件更新").Bold().FontSize(17)
	if u.Message != "" {
		ui.Text(c, u.Message)
	}
	if u.LatestVersion != "" {
		ui.Text(c, "最新版本："+u.LatestVersion)
	}
	if u.DownloadedPath != "" {
		ui.Text(c, u.DownloadedPath)
	}
	if u.LogPath != "" {
		ui.Text(c, u.LogPath)
	}
	ui.Row(c).Gap(8).Children(func() {
		busy := p.updating || u.State == "installing"
		ui.Button(c, "检查更新").Disabled(busy).OnClick(p.checkUpdate)
		ui.Button(c, "下载更新").Disabled(busy || !u.Available || u.State == "downloaded").OnClick(func() { p.updateJob("正在下载更新…", p.service.DownloadUpdate) })
		ui.PrimaryButton(c, "安装并重启").Disabled(busy || p.busy || u.State != "downloaded").OnClick(func() {
			p.ask("安装更新将退出 OneTiny 并停止当前共享。", "安装并重启", func() {
				p.updateJob("正在启动安装…", func() (app.UpdateStatusDTO, error) {
					_, err := p.service.InstallUpdate()
					st, _ := p.service.GetUpdateStatus()
					return st, err
				})
			})
		})
	})
}
func (p *panel) checkUpdate() { p.updateJob("正在检查更新…", p.service.CheckUpdate) }
func (p *panel) updateJob(message string, work func() (app.UpdateStatusDTO, error)) {
	if p.updating {
		return
	}
	p.updating = true
	p.update.Message = message
	p.launch(func() func() {
		st, err := work()
		return func() {
			p.updating = false
			p.update = st
			if err != nil {
				p.update.Message = err.Error()
			}
		}
	})
}
