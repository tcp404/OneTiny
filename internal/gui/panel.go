package gui

import (
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pkg/errors"
	"github.com/tcp404/OneTiny/internal/accesslog"
	"github.com/tcp404/OneTiny/internal/app"
	"github.com/tcp404/OneTiny/resource"
)

var pageMeta = map[string]struct {
	no, title string
}{
	"home":  {"01", "共享概览"},
	"perm":  {"02", "访问权限"},
	"logs":  {"03", "访问记录"},
	"about": {"04", "关于 OneTiny"},
}

// The panel owns only presentation state. Workers capture their inputs on the
// main thread and return a completion function for Window.Update.
type panel struct {
	service  *Service
	launch   func(func() func())
	status   app.StatusDTO
	update   app.UpdateStatusDTO
	theme    *ui.Theme
	brand    *ui.Bitmap
	page     string
	busy     bool
	updating bool
	notice   string

	settingsOpen             bool
	port, depth, items, size string

	folders, clearFolders bool
	folderError           string

	editing         bool
	credentials     app.CredentialPatchDTO
	credentialError string

	confirming bool
	question   string
	action     string
	confirmed  func()

	event      string
	since      string
	until      string
	sinceOpen  bool
	untilOpen  bool
	sinceDraft time.Time
	untilDraft time.Time
	logResults app.LogPage
	logFilter  app.LogFilterDTO
	logStarts  []*accesslog.Cursor
	logIndex   int
	logOpen    int
	navHover   string
	powerDown  bool
	recent     []app.LogEntryDTO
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
	logo, err := resource.FS.ReadFile("logo/logo.png")
	if err != nil {
		return nil, err
	}
	brand, err := ui.DecodeBitmapScaled(logo, 64)
	if err != nil {
		return nil, err
	}
	p := &panel{
		service: service,
		status:  status,
		update:  update,
		theme:   panelTheme(),
		brand:   brand,
		page:    "home",
		event:   "全部",
		logOpen: -1,
	}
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
				if p.notice == "" {
					p.notice = "设置已保存"
				}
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
func (p *panel) navigate(page string) {
	p.page = page
	p.onPageChange()
}
func (p *panel) onPageChange() {
	switch p.page {
	case "home":
		p.refreshRecent()
	case "logs":
		p.refreshLogs()
	}
}

func (p *panel) view(c *ui.Context) {
	c.SetTheme(p.theme)
	ui.Row(c).Fill().Children(func() {
		p.rail(c)
		ui.Column(c).Grow(1).FillHeight().Padding(32).Gap(14).Children(func() {
			p.title(c)
			if p.notice != "" {
				ui.Text(c, p.notice).FontSize(13).TextColor(colorAction)
			} else if p.busy {
				ui.Text(c, "正在处理…").FontSize(13).TextColor(colorMuted)
			}
			switch p.page {
			case "perm":
				p.permissionsPage(c)
			case "logs":
				p.logPage(c)
			case "about":
				p.aboutPage(c)
			default:
				p.homePage(c)
			}
		})
	})
	p.modals(c)
}

func (p *panel) rail(c *ui.Context) {
	bar := c.TitleBar()
	top := 26 - float32(bar.Bottom)
	if top < 8 {
		top = 8
	}
	ui.Column(c).Width(190).FillHeight().Background(colorMist).BorderWidth(0, 1, 0, 0).BorderColor(colorLine).Children(func() {
		if bar.Bottom > 0 {
			ui.Row(c).Height(float32(bar.Bottom)).FillWidth().DragWindow()
		}
		ui.Column(c).Grow(1).Padding(top, 14, 14, 14).Gap(26).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(10).Margin(0, 0, 0, 6).DragWindow().Children(func() {
				ui.Image(c, p.brand).Width(28).Height(28)
				ui.Text(c, "OneTiny").FontSize(20).Bold().LetterSpacing(-1)
			})
			ui.Column(c).Children(func() {
				ui.Text(c, "管理端 / HOST").FontSize(10).LetterSpacing(1.2).FontWeight(650).TextColor(colorMuted).Padding(0, 9).Margin(0, 0, 9, 0)
				ui.Column(c).Children(func() {
					p.navItem(c, "home", iconHome, "共享概览")
					p.navItem(c, "perm", iconShield, "访问权限")
					p.navItem(c, "logs", iconLog, "访问记录")
				})
			})
			ui.Box(c).Grow(1)
			ui.Column(c).Padding(14, 0, 0, 0).BorderWidth(1, 0, 0, 0).BorderColor(colorLine).Children(func() {
				p.navItem(c, "about", iconInfo, "关于 OneTiny")
			})
		})
	})
}

func (p *panel) navItem(c *ui.Context, page string, icon *ui.SVG, label string) {
	selected := p.page == page
	background, foreground, weight := ui.Transparent, colorMuted, 500
	if selected {
		background, foreground, weight = colorSelected, colorDeep, 700
	} else if p.navHover == page {
		background, foreground = ui.Hex("#ebeff6"), colorInk
	}
	item := ui.ButtonBase(c).Height(40).FillWidth().Margin(2, 0).Padding(10, 11).Radius(7).Gap(8).Justify(ui.Start).Background(background).Cursor(ui.CursorPointer).Label(label).Children(func() {
		ui.Icon(c, icon).FontSize(18).TextColor(foreground)
		ui.Text(c, label).FontSize(14).FontWeight(weight).TextColor(foreground)
	})
	if item.Hovered() {
		p.navHover = page
	} else if p.navHover == page {
		p.navHover = ""
	}
	item.OnClick(func() { p.navigate(page) })
}

func (p *panel) title(c *ui.Context) {
	meta := pageMeta[p.page]
	ui.Row(c).AlignItems(ui.Center).Gap(12).Margin(0, 0, 9, 0).DragWindow().Children(func() {
		ui.Column(c).Grow(1).Gap(3).Children(func() {
			kicker(c, "HOST PANEL　/　"+meta.no)
			pageTitle(c, meta.title)
		})
		if p.page != "home" {
			statusBadge(c, p.status.Running)
		}
	})
}

func (p *panel) homePage(c *ui.Context) {
	ui.Scroll(c.Key(p.page)).Grow(1).Children(func() {
		ui.Column(c).Gap(14).Children(func() {
			p.hero(c)
			ui.Row(c).Gap(14).AlignItems(ui.Start).Children(func() {
				p.directoryCard(c)
				p.permissionCard(c)
			})
			p.recentCard(c)
		})
	})
}

func (p *panel) hero(c *ui.Context) {
	ui.Column(c).Padding(24, 26).Radius(12).Background(colorDeep).Children(func() {
		ui.Row(c).FillWidth().Padding(0, 0, 13, 0).BorderWidth(0, 0, 1, 0).BorderColor(colorHairline).Children(func() {
			ui.Column(c).Gap(4).Children(func() {
				kickerOnDark(c, "共享服务")
				statusBadge(c, p.status.Running).AlignSelf(ui.Start)
			})
		})
		ui.Row(c).Margin(17, 0, 0, 0).Gap(24).AlignItems(ui.Center).Children(func() {
			ui.Column(c).Grow(1).Children(func() {
				ui.Text(c, ternary(p.status.Running, "局域网地址", "共享目录已就绪")).FontSize(10).LetterSpacing(1.2).FontWeight(650).TextColor(colorOnDark).Margin(0, 0, 6, 0)
				if p.status.Running {
					ui.Text(c, p.status.Address).FontSize(30).Bold().LetterSpacing(-1.35).LineHeight(1.35).TextColor(colorSurface).SingleLine()
				} else {
					ui.Text(c, "准备好后，开始共享").FontSize(30).Bold().LetterSpacing(-1.35).LineHeight(1.35).TextColor(colorSurface)
				}
				ui.Text(c, p.heroHint()).FontSize(13).LineHeight(1.55).TextColor(colorOnDark).Margin(4, 0, 0, 0)
				ui.Row(c).Margin(17, 0, 0, 0).Gap(10).AlignItems(ui.Center).Children(func() {
					copy := ui.ButtonBase(c).Height(38).Padding(8, 13).Radius(7).Gap(7).Background(colorDeepSoft).Disabled(p.status.Address == "").Cursor(ui.CursorPointer).Children(func() {
						ui.Icon(c, iconCopy).FontSize(14).TextColor(colorDeep)
						ui.Text(c, "复制地址").FontSize(13).FontWeight(600).TextColor(colorDeep)
					})
					copy.OnClick(func() { c.WriteClipboardThen(p.status.Address, func(err error) { p.result(err, "地址已复制") }) })
					textLinkOnDark(c, "查看访客页面", iconOut).OnClick(func() { p.result(p.service.OpenShareAddress(), "") })
				})
			})
			p.powerButton(c)
		})
	})
}

func (p *panel) powerButton(c *ui.Context) {
	running := p.status.Running
	fill, inner, icon := colorPowerOn, colorPowerOnInner, ui.Hex("#f4f8ff")
	wash, outer, glow := colorPowerOnWash, colorPowerOnOuter, colorPowerOnGlow
	if !running {
		fill, inner, icon = colorPowerOff, colorPowerOffInner, colorPowerOffIcon
		wash, outer, glow = colorPowerOffWash, colorPowerOffOuter, ui.Transparent
	}
	if p.powerDown {
		fill = fill.Mix(ui.Hex("#ffffff"), 0.12)
	}
	target := float32(1)
	if p.powerDown {
		target = 0.955
	}
	label := ternary(running, "停止共享", "启动共享")
	button := ui.ButtonBase(c).Key("power").Width(112).Height(112).Radius(56).
		Background(wash).Border(1, outer).Shadow(0, 0, 28, 4, glow).
		Transition(ui.ElementTransition{Duration: 180 * time.Millisecond, Colors: true, Shadows: true}).
		Disabled(p.busy).Cursor(ui.CursorPointer).Label(label).Tooltip(label).
		Children(func() {
			ui.Box(c).Key("power-face").Width(92).Height(92).Radius(46).Background(fill).Border(1, inner).
				Transition(ui.ElementTransition{Duration: 180 * time.Millisecond, Colors: true}).
				AlignItems(ui.Center).Justify(ui.Center).Children(func() {
				ui.Icon(c, iconPower).FontSize(38).TextColor(icon)
			})
		})
	scale := button.Animate("power-scale", target, 120*time.Millisecond)
	button.Scale(scale, scale)
	p.powerDown = button.Pressed()
	button.OnClick(func() {
		if running {
			p.change(p.service.StopSharing, false)
			return
		}
		p.change(p.service.StartSharing, false)
	})
}

func (p *panel) heroHint() string {
	if p.status.Running {
		return "让对方连接同一网络，然后用浏览器打开此地址。"
	}
	return "将共享「" + filepath.Base(p.status.Config.RootPath) + "」，也可以先更换下方目录。"
}

func (p *panel) directoryCard(c *ui.Context) {
	root := p.status.Config.RootPath
	card(c, func() {
		ui.Row(c).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "共享目录").FontSize(17).Bold().Grow(1)
			textLink(c, "更换目录", iconFolder).OnClick(func() { p.openFolders() })
		})
		ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
			ui.Box(c).Width(44).Height(44).Radius(9).Background(colorSelected).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
				ui.Icon(c, iconFolder).FontSize(20).TextColor(colorAction)
			})
			ui.Column(c).Grow(1).Gap(2).Children(func() {
				ui.Text(c, filepath.Base(root)).FontSize(18).Bold().SingleLine()
				ui.Text(c, displayRoot(root)).FontSize(12).TextColor(colorMuted).SingleLine()
			})
		})
		textLink(c, "端口 "+p.port, iconNet).OnClick(func() { p.settingsOpen = true })
	}).Grow(1)
}

func (p *panel) permissionCard(c *ui.Context) {
	card(c, func() {
		ui.Row(c).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "访问权限").FontSize(17).Bold().Grow(1)
			textLink(c, "详情", iconArrow).OnClick(func() { p.navigate("perm") })
		})
		p.uploadSwitch(c, false)
		p.secureSwitchRow(c, false)
	}).Grow(1)
}

func (p *panel) recentCard(c *ui.Context) {
	ui.Column(c).Padding(18).Gap(4).Radius(10).Background(colorSurface).Border(1, colorLine).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
			ui.Text(c, "最近访问").FontSize(17).Bold().Grow(1)
			textLink(c, "全部记录", iconArrow).OnClick(func() { p.navigate("logs") })
		})
		if len(p.recent) == 0 {
			ui.Text(c, "暂无最近访问。").FontSize(13).TextColor(colorMuted).Padding(6, 2)
			return
		}
		for _, e := range p.recent {
			entry := e
			ui.Row(c).AlignItems(ui.Center).Gap(10).Padding(8, 2).BorderWidth(1, 0, 0, 0).BorderColor(colorLine).Children(func() {
				ui.Text(c, entry.Time.Local().Format("15:04:05")).FontSize(12).TextColor(colorMuted).Width(68)
				ui.Icon(c, entryIcon(entry.Event)).FontSize(14).TextColor(colorMuted)
				ui.Text(c, entrySummary(entry)).FontSize(13).Grow(1).SingleLine()
				ui.Text(c, entry.ClientIP).FontSize(11).TextColor(colorMuted)
			})
		}
	})
}

func (p *panel) permissionsPage(c *ui.Context) {
	ui.Scroll(c.Key(p.page)).Grow(1).Children(func() {
		ui.Column(c).Gap(12).Children(func() {
			card(c, func() {
				ui.Text(c, "谁能使用这个共享？").FontSize(17).Bold()
				p.uploadSwitch(c, true)
				p.secureSwitchRow(c, true)
			})
			ui.Text(c, "登录保护只限制访问，不加密 HTTP 传输。请仅在可信局域网中共享。").FontSize(12).TextColor(colorMuted)
			if p.status.Config.IsSecure {
				ui.Row(c).Gap(8).Children(func() {
					ui.Button(c, "账号设置").Disabled(p.busy).OnClick(func() { p.openCredentials(false) })
					ui.Text(c, ternary(p.status.HasCredentials, "已配置共享账号", "尚未配置账号")).FontSize(12).TextColor(colorMuted)
				})
			}
		})
	})
}

func (p *panel) uploadSwitch(c *ui.Context, detail bool) {
	upload := p.status.Config.IsAllowUpload
	hint := ""
	if detail {
		hint = "访客可以将文件保存到共享目录。"
	}
	p.switchRow(c, "允许上传", hint, &upload, func() {
		p.patch(app.ConfigPatchDTO{IsAllowUpload: &upload}, false)
	})
}

func (p *panel) secureSwitchRow(c *ui.Context, detail bool) {
	secure := p.status.Config.IsSecure
	hint := ""
	if detail {
		hint = "启用后，访客须先输入共享账号。"
	}
	p.switchRow(c, "登录保护", hint, &secure, func() {
		if secure && !p.status.HasCredentials {
			p.openCredentials(true)
			return
		}
		p.patch(app.ConfigPatchDTO{IsSecure: &secure}, false)
	})
}

func (p *panel) switchRow(c *ui.Context, title, hint string, on *bool, change func()) {
	ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
		ui.Column(c).Grow(1).Gap(1).Children(func() {
			ui.Text(c, title).FontWeight(600)
			if hint != "" {
				ui.Text(c, hint).FontSize(12).TextColor(colorMuted)
			}
		})
		ui.Switch(c, on).Label("切换" + title).OnChange(change)
	})
}

func (p *panel) openFolders() {
	p.folders = true
	p.clearFolders = false
	p.folderError = ""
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

func (p *panel) modals(c *ui.Context) {
	ui.Modal(c, &p.settingsOpen, func() { p.settingsForm(c) })
	ui.Modal(c, &p.folders, func() { p.folderPicker(c) })
	ui.Modal(c, &p.editing, func() { p.credentialForm(c) })
	if !p.editing {
		p.credentials = app.CredentialPatchDTO{}
		p.credentialError = ""
	}
	ui.Modal(c, &p.confirming, func() {
		ui.Text(c, p.question).Bold()
		ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
			ui.Button(c, "取消").OnClick(func() { p.confirming = false })
			ui.PrimaryButton(c, p.action).OnClick(func() { p.confirming = false; p.confirmed() })
		})
	})
	if !p.confirming {
		p.confirmed = nil
	}
}

func (p *panel) settingsForm(c *ui.Context) {
	ui.Text(c, "共享设置").Bold().FontSize(19)
	ui.Text(c, "端口与共享限制只影响桌面端保存的配置。").FontSize(12).TextColor(colorMuted)
	settingsField(c, "监听端口", &p.port, "1–65535", p.busy)
	settingsField(c, "最大访问层级", &p.depth, "0–255", p.busy)
	settingsField(c, "临时列表容量", &p.items, "条", p.busy)
	settingsField(c, "单条大小上限", &p.size, "例如 10MB", p.busy)
	if p.status.Running {
		ui.Text(c, "正在共享时修改端口，需要确认并重启服务。").FontSize(12).TextColor(colorWarning)
	}
	ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
		ui.Button(c, "取消").OnClick(func() { p.settingsOpen = false })
		ui.PrimaryButton(c, "保存").Disabled(p.busy).OnClick(func() { p.settingsOpen = false; p.saveSettings() })
	})
}

func settingsField(c *ui.Context, label string, value *string, hint string, busy bool) {
	ui.Column(c).Gap(3).Children(func() {
		ui.Text(c, label).FontSize(12).TextColor(colorMuted)
		ui.TextInput(c, value).Placeholder(hint).Width(220).Disabled(busy)
	})
}

func (p *panel) folderPicker(c *ui.Context) {
	ui.Text(c, "更换目录").Bold().FontSize(19)
	ui.Text(c, "最近共享").Bold()
	if len(p.status.RecentRoots) == 0 {
		ui.Text(c, "暂无记录。成功共享后，目录会出现在这里。").FontSize(13).TextColor(colorMuted)
	}
	for _, path := range p.status.RecentRoots {
		root := path
		ui.Row(c).Key(root).Gap(6).AlignItems(ui.Center).Children(func() {
			current := root == p.status.Config.RootPath
			label := root
			if current {
				label = "当前 · " + label
			}
			ui.Button(c, label).Grow(1).Disabled(current || p.busy).OnClick(func() { p.selectRoot(root) })
			ui.Button(c, "移除").Disabled(p.busy).OnClick(func() { p.forgetRoot(root) })
		})
	}
	if p.folderError != "" {
		ui.Text(c, p.folderError).FontSize(12).TextColor(colorDanger)
	}
	if p.clearFolders {
		ui.Text(c, "只清除历史记录，不会删除文件或停止共享。").FontSize(12).TextColor(colorMuted)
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
func (p *panel) openCredentials(enable bool) {
	p.credentials = app.CredentialPatchDTO{EnableSecure: enable}
	p.credentialError = ""
	p.editing = true
}
func (p *panel) credentialForm(c *ui.Context) {
	ui.Text(c, "设置共享账号").Bold().FontSize(19)
	ui.TextInput(c, &p.credentials.Username).Label("用户名").Placeholder("用户名").AutoFocus()
	ui.TextInput(c, &p.credentials.Password).Label("密码").Placeholder("密码").Password()
	ui.TextInput(c, &p.credentials.ConfirmPassword).Label("确认密码").Placeholder("确认密码").Password()
	if p.credentialError != "" {
		ui.Text(c, p.credentialError).FontSize(12).TextColor(colorDanger)
	}
	ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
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
	f := app.LogFilterDTO{Event: logEventValue(event)}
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

func logEventValue(label string) string {
	switch label {
	case "访问":
		return "access"
	case "下载":
		return "download"
	case "上传":
		return "upload"
	case "登录":
		return "login"
	case "拒绝":
		return "reject"
	case "错误":
		return "error"
	default:
		return ""
	}
}

func ternary[T any](ok bool, yes, no T) T {
	if ok {
		return yes
	}
	return no
}

func kickerOnDark(c *ui.Context, text string) {
	ui.Text(c, text).FontSize(10).LetterSpacing(1.2).FontWeight(650).TextColor(colorOnDark)
}

func textLinkOnDark(c *ui.Context, label string, icon *ui.SVG) ui.Element {
	return ui.Row(c).Gap(6).AlignItems(ui.Center).Cursor(ui.CursorPointer).Children(func() {
		if icon != nil {
			ui.Icon(c, icon).TextColor(colorSurface).FontSize(13)
		}
		ui.Text(c, label).FontSize(13).FontWeight(600).TextColor(colorSurface)
	})
}
