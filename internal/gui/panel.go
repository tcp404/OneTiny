package gui

import (
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pkg/errors"
	"github.com/tcp404/OneTiny/internal/app"
)

// The panel owns only presentation state. Workers capture their inputs on the
// main thread and return a completion function for Window.Update.
type panel struct {
	service                  *Service
	launch                   func(func() func())
	status                   app.StatusDTO
	update                   app.UpdateStatusDTO
	tab                      int
	busy, updating           bool
	notice                   string
	port, depth, items, size string
	folders, clearFolders    bool
	folderError              string
	editing                  bool
	credentials              app.CredentialPatchDTO
	credentialError          string
	confirming               bool
	question, action         string
	confirmed                func()
	event, since, until      string
	logResults               app.LogPage
	logFilter                app.LogFilterDTO
}

func newPanel(service *Service) (*panel, error) {
	status, err := service.GetStatus()
	if err != nil {
		return nil, err
	}
	update, err := service.GetUpdateStatus()
	if err != nil {
		return nil, err
	}
	p := &panel{service: service, status: status, update: update, event: "全部"}
	p.resetFields()
	return p, nil
}
func (p *panel) resetFields() {
	cfg := p.status.Config
	p.port = strconv.Itoa(cfg.Port)
	p.depth = strconv.Itoa(int(cfg.MaxLevel))
	p.items = strconv.Itoa(cfg.ScratchMaxItems)
	p.size = cfg.ScratchMaxItemSize
}
func (p *panel) run(work func() func()) {
	if p.busy {
		return
	}
	p.busy = true
	p.notice = ""
	p.launch(func() func() { done := work(); return func() { p.busy = false; done() } })
}
func (p *panel) result(err error, message string) {
	if err != nil {
		p.notice = err.Error()
	} else {
		p.notice = message
	}
}
func (p *panel) change(work func() (app.StatusDTO, error), saved bool) {
	p.run(func() func() {
		st, err := work()
		return func() {
			p.status = st
			p.result(err, st.LastError)
			if err == nil && saved {
				p.resetFields()
				p.notice = "设置已保存"
			}
		}
	})
}
func (p *panel) patch(v app.ConfigPatchDTO, saved bool) {
	p.change(func() (app.StatusDTO, error) { return p.service.UpdateConfig(v) }, saved)
}
func (p *panel) ask(question, action string, fn func()) {
	if p.busy {
		return
	}
	p.question, p.action, p.confirmed, p.confirming = question, action, fn, true
}
func (p *panel) view(c *ui.Context) {
	t := c.Theme()
	ui.Column(c).Fill().Padding(22).Gap(12).Background(t.Background).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
			ui.Text(c, "OneTiny").Bold().FontSize(26)
			ui.Text(c, "局域网文件共享").TextColor(t.TextMuted)
		})
		ui.Row(c).Padding(14).Gap(10).Radius(10).AlignItems(ui.Center).Background(t.Surface).Children(func() {
			ui.Column(c).Grow(1).Gap(4).Children(func() {
				ui.Text(c, p.status.StateLabel).Bold()
				addr := p.status.Address
				if addr == "" {
					addr = "服务未启动"
				}
				ui.Text(c, addr).SingleLine()
			})
			if ui.Button(c, "复制地址").Disabled(p.status.Address == "").Clicked() {
				c.WriteClipboardThen(p.status.Address, func(err error) { p.result(err, "地址已复制") })
			}
			if ui.Button(c, "浏览器打开").Disabled(p.status.Address == "" || p.busy).Clicked() {
				p.result(p.service.OpenShareAddress(), "")
			}
			if p.status.Running {
				ui.Button(c, "停止共享").Disabled(p.busy).OnClick(func() { p.change(p.service.StopSharing, false) })
			} else {
				ui.PrimaryButton(c, "启动共享").Disabled(p.busy).OnClick(func() { p.change(p.service.StartSharing, false) })
			}
		})
		if ui.Tabs(c, &p.tab, "共享设置", "安全", "访问日志", "关于").Changed() && p.tab == 2 && !p.busy {
			p.refreshLogs()
		}
		if p.notice != "" {
			ui.Text(c, p.notice).TextColor(t.Accent)
		} else if p.busy {
			ui.Text(c, "正在处理…").TextColor(t.TextMuted)
		}
		if p.tab == 2 {
			p.logPage(c)
			return
		}
		ui.Scroll(c.Key(p.tab)).Grow(1).Children(func() {
			ui.Column(c).Padding(6).Gap(12).Children(func() {
				switch p.tab {
				case 0:
					p.settings(c)
				case 1:
					p.security(c)
				case 3:
					p.about(c)
				}
			})
		})
	})
	ui.Modal(c, &p.folders, func() { p.folderPicker(c) })
	ui.Modal(c, &p.editing, func() { p.credentialForm(c) })
	if !p.editing {
		p.credentials = app.CredentialPatchDTO{}
		p.credentialError = ""
	}
	ui.Modal(c, &p.confirming, func() {
		ui.Text(c, p.question).Bold()
		ui.Row(c).Gap(8).Children(func() {
			ui.Button(c, "取消").OnClick(func() { p.confirming = false })
			ui.PrimaryButton(c, p.action).OnClick(func() { p.confirming = false; p.confirmed() })
		})
	})
	if !p.confirming {
		p.confirmed = nil
	}
}

func field(c *ui.Context, label string, value *string, hint string, busy bool) {
	ui.Row(c.Key(label)).AlignItems(ui.Center).Gap(12).Children(func() {
		ui.Text(c, label).Width(148)
		ui.TextInput(c, value).Label(label).Placeholder(hint).Width(240).Disabled(busy)
	})
}
func (p *panel) settings(c *ui.Context) {
	ui.Text(c, "共享设置").FontSize(19).Bold()
	ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
		ui.Text(c, "共享目录").Width(148)
		ui.Text(c, p.status.Config.RootPath).Grow(1)
		ui.Button(c, "更换目录").Disabled(p.busy).OnClick(func() { p.folders = true; p.clearFolders = false; p.folderError = "" })
	})
	upload := p.status.Config.IsAllowUpload
	ui.Checkbox(c, &upload, "允许上传").Disabled(p.busy).OnChange(func() { p.patch(app.ConfigPatchDTO{IsAllowUpload: &upload}, false) })
	p.secureSwitch(c)
	field(c, "监听端口", &p.port, "1–65535", p.busy)
	field(c, "最大访问层级", &p.depth, "0–255", p.busy)
	field(c, "临时列表容量", &p.items, "条", p.busy)
	field(c, "单条大小上限", &p.size, "例如 10MB", p.busy)
	ui.Row(c).Gap(8).Children(func() {
		ui.PrimaryButton(c, "保存设置").Disabled(p.busy).OnClick(p.saveSettings)
		ui.Button(c, "还原未保存的编辑").Disabled(p.busy).OnClick(p.resetFields)
	})
}
func (p *panel) saveSettings() {
	port, err := strconv.Atoi(strings.TrimSpace(p.port))
	if err != nil || port < 1 || port > 65535 {
		p.notice = "端口必须在 1–65535 之间"
		return
	}
	depth, err := strconv.ParseUint(strings.TrimSpace(p.depth), 10, 8)
	if err != nil {
		p.notice = "访问层级必须在 0–255 之间"
		return
	}
	items, err := strconv.Atoi(strings.TrimSpace(p.items))
	if err != nil || items < 1 {
		p.notice = "临时列表容量必须是正整数"
		return
	}
	size := strings.TrimSpace(p.size)
	if size == "" {
		p.notice = "请填写单条大小上限"
		return
	}
	patch := app.ConfigPatchDTO{MaxLevel: new(uint8(depth)), ScratchMaxItems: &items, ScratchMaxItemSize: &size}
	if port != p.status.Config.Port || p.status.PortRestartRequired {
		patch.Port = &port
		if p.status.Running {
			p.ask("修改端口会中断当前共享并重启服务。", "保存并重启", func() { patch.RestartPort = true; p.patch(patch, true) })
			return
		}
	}
	p.patch(patch, true)
}
func (p *panel) folderPicker(c *ui.Context) {
	ui.Text(c, "更换目录").Bold().FontSize(19)
	ui.Text(c, "最近共享").Bold()
	if len(p.status.RecentRoots) == 0 {
		ui.Text(c, "暂无记录。成功共享后，目录会出现在这里。")
	}
	for _, path := range p.status.RecentRoots {
		ui.Row(c.Key(path)).Gap(6).AlignItems(ui.Center).Children(func() {
			current := path == p.status.Config.RootPath
			label := path
			if current {
				label = "当前 · " + path
			}
			ui.Button(c, label).Grow(1).Disabled(current || p.busy).OnClick(func() { p.selectRoot(path) })
			ui.Button(c, "移除").Disabled(p.busy).OnClick(func() { p.forgetRoot(path) })
		})
	}
	if p.folderError != "" {
		ui.Text(c, p.folderError).TextColor(c.Theme().Accent)
	}
	if p.clearFolders {
		ui.Text(c, "只清除历史记录，不会删除文件或停止共享。")
		ui.Row(c).Gap(8).Children(func() {
			ui.Button(c, "保留记录").OnClick(func() { p.clearFolders = false })
			ui.Button(c, "确认清空").Disabled(p.busy).OnClick(func() { p.forgetRoot("") })
		})
		return
	}
	ui.Row(c).Gap(8).Children(func() {
		ui.PrimaryButton(c, "选择其他文件夹").Disabled(p.busy).OnClick(func() { p.selectRoot("") })
		ui.Button(c, "取消").Disabled(p.busy).OnClick(func() { p.folders = false })
		if len(p.status.RecentRoots) > 0 {
			ui.Button(c, "清空记录").Disabled(p.busy).OnClick(func() { p.clearFolders = true })
		}
	})
}
func (p *panel) forgetRoot(path string) {
	p.run(func() func() {
		st, err := p.service.forgetRecentRoot(path)
		return func() {
			p.clearFolders = false
			p.folderError = ""
			if err != nil {
				p.folderError = err.Error()
				return
			}
			p.status = st
		}
	})
}
func (p *panel) selectRoot(path string) {
	current := p.status.Config.RootPath
	p.run(func() func() {
		if path == "" {
			var err error
			path, err = p.service.ChooseDirectory(current)
			if err != nil {
				return func() { p.folderError = err.Error() }
			}
			if path == "" {
				return func() {}
			}
		}
		st, err := p.service.UpdateConfig(app.ConfigPatchDTO{RootPath: &path})
		return func() {
			p.status = st
			if err != nil {
				p.folderError = err.Error()
				return
			}
			p.folders = false
			p.notice = st.LastError
			if p.notice == "" {
				p.notice = "共享目录已更新"
			}
		}
	})
}
func (p *panel) secureSwitch(c *ui.Context) {
	secure := p.status.Config.IsSecure
	ui.Checkbox(c, &secure, "登录保护").Disabled(p.busy).OnChange(func() {
		if secure && !p.status.HasCredentials {
			p.openCredentials(true)
			return
		}
		p.patch(app.ConfigPatchDTO{IsSecure: &secure}, false)
	})
}
func (p *panel) security(c *ui.Context) {
	ui.Text(c, "访问权限").FontSize(19).Bold()
	if p.status.HasCredentials {
		ui.Text(c, "已配置账号")
	} else {
		ui.Text(c, "尚未配置账号，启用登录保护前请先设置密码。")
	}
	p.secureSwitch(c)
	ui.Button(c, "账号设置").Disabled(p.busy).OnClick(func() { p.openCredentials(false) })
}
func (p *panel) openCredentials(enable bool) {
	p.credentials = app.CredentialPatchDTO{EnableSecure: enable}
	p.credentialError = ""
	p.editing = true
}
func (p *panel) credentialForm(c *ui.Context) {
	ui.Text(c, "设置共享账号").Bold()
	ui.TextInput(c, &p.credentials.Username).Label("用户名").Placeholder("用户名").AutoFocus()
	ui.TextInput(c, &p.credentials.Password).Label("密码").Placeholder("密码").Password()
	ui.TextInput(c, &p.credentials.ConfirmPassword).Label("确认密码").Placeholder("确认密码").Password()
	if p.credentialError != "" {
		ui.Text(c, p.credentialError)
	}
	ui.Row(c).Gap(8).Children(func() {
		ui.Button(c, "取消").Disabled(p.busy).OnClick(func() { p.editing = false })
		ui.PrimaryButton(c, "保存账号").Disabled(p.busy).OnClick(func() {
			v := p.credentials
			p.run(func() func() {
				st, err := p.service.SetCredentials(v)
				return func() {
					p.status = st
					if err != nil {
						p.credentialError = err.Error()
						p.notice = err.Error()
						return
					}
					p.editing = false
					p.notice = "账号已保存"
				}
			})
		})
	})
}

func parseFilter(event, since, until string) (app.LogFilterDTO, error) {
	f := app.LogFilterDTO{Event: event}
	if event == "全部" {
		f.Event = ""
	}
	for _, field := range []struct {
		text string
		dst  **time.Time
	}{{since, &f.Since}, {until, &f.Until}} {
		if v := strings.TrimSpace(field.text); v != "" {
			t, err := time.ParseInLocation("2006-01-02 15:04", v, time.Local)
			if err != nil {
				return f, errors.New("时间格式应为 YYYY-MM-DD HH:MM")
			}
			*field.dst = &t
		}
	}
	if f.Since != nil && f.Until != nil && f.Since.After(*f.Until) {
		return f, errors.New("开始时间不能晚于结束时间")
	}
	return f, nil
}
