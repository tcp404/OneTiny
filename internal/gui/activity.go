package gui

import (
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/tcp404/OneTiny/internal/accesslog"
	"github.com/tcp404/OneTiny/internal/app"
)

var logEventOptions = []string{"全部", "访问", "下载", "上传", "登录", "拒绝", "错误"}

func (p *panel) logPage(c *ui.Context) {
	ui.Column(c).Grow(1).FillHeight().Gap(12).Children(func() {
		p.filterCard(c)
		p.logCard(c)
		p.retentionRow(c)
	})
}

func (p *panel) filterCard(c *ui.Context) {
	card(c, func() {
		ui.Row(c).Gap(12).AlignItems(ui.End).Children(func() {
			p.timePickerField(c, "开始时间", &p.since, &p.sinceOpen, &p.sinceDraft)
			p.timePickerField(c, "结束时间", &p.until, &p.untilOpen, &p.untilDraft)
			ui.PrimaryButton(c, "确定").Disabled(p.busy).OnClick(p.refreshLogs)
		})
	})
}

func (p *panel) timePickerField(c *ui.Context, label string, value *string, open *bool, draft *time.Time) {
	ui.Column(c).Gap(3).Children(func() {
		ui.Text(c, label).FontSize(12).TextColor(colorMuted)
		field := ui.ButtonBase(c).Height(38).Width(190).Padding(0, 10).Gap(8).Justify(ui.Start).
			Background(colorSurface).Border(1, colorEdge).Radius(7).Cursor(ui.CursorPointer).Label(label).
			Children(func() {
				ui.Icon(c, iconCalendar).FontSize(15).TextColor(colorMuted)
				shown, foreground := *value, colorInk
				if shown == "" {
					shown, foreground = "选择时间", colorMuted
				}
				ui.Text(c, shown).FontSize(13).TextColor(foreground)
			})
		field.OnClick(func() {
			if !*open {
				if t, err := time.ParseInLocation("2006-01-02 15:04", *value, time.Local); err == nil {
					*draft = t
				} else {
					now := time.Now()
					*draft = time.Date(now.Year(), now.Month(), now.Day(), now.Hour(), now.Minute(), 0, 0, time.Local)
				}
			}
			*open = !*open
		})
		ui.Popover(c, field, open, func() {
			ui.Column(c).Width(292).Padding(14).Gap(10).Children(func() {
				ui.Text(c, label).FontSize(15).Bold()
				ui.Calendar(c, draft)
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Text(c, "时间").FontSize(12).TextColor(colorMuted)
					ui.TimeInput(c, draft).Label("时间")
				})
				ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
					ui.Button(c, "清除").OnClick(func() { *value = ""; *open = false })
					ui.Button(c, "取消").OnClick(func() { *open = false })
					ui.PrimaryButton(c, "完成").OnClick(func() {
						*value = draft.Format("2006-01-02 15:04")
						*open = false
					})
				})
			})
		})
	})
}

func (p *panel) logCard(c *ui.Context) {
	ui.Column(c).Padding(18).Gap(10).Radius(10).Background(colorSurface).Border(1, colorLine).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
			ui.Column(c).Grow(1).Gap(2).Children(func() {
				ui.Text(c, "日志明细").FontSize(17).Bold()
				ui.Text(c, "按本机时间倒序 · 点击记录查看请求 ID 和状态").FontSize(12).TextColor(colorMuted)
			})
			ui.Text(c, "事件").FontSize(12).TextColor(colorMuted)
			if ui.Select(c, &p.event, logEventOptions).Width(108).Changed() {
				p.refreshLogs()
			}
			ui.Button(c, "导出匹配 CSV").Disabled(p.busy).OnClick(p.exportLogs)
		})
		if p.status.DroppedLogs > 0 {
			ui.Text(c, "本进程未写入日志："+strconv.FormatUint(p.status.DroppedLogs, 10)+" 条").FontSize(12).TextColor(colorWarning)
		}
		ui.Scroll(c.Key("log-rows")).Grow(1).Children(func() {
			if len(p.logResults.Entries) == 0 {
				ui.Text(c, "暂无匹配的访问日志").FontSize(13).TextColor(colorMuted).Padding(12, 2)
			}
			for i, e := range p.logResults.Entries {
				index, entry := i, e
				open := p.logOpen == index
				ui.Column(c).Key(index).Children(func() {
					ui.Row(c).Padding(9, 2).Gap(10).AlignItems(ui.Center).BorderWidth(1, 0, 0, 0).BorderColor(colorLine).Cursor(ui.CursorPointer).OnClick(func() {
						if p.logOpen == index {
							p.logOpen = -1
						} else {
							p.logOpen = index
						}
					}).Children(func() {
						ui.Text(c, entry.Time.Local().Format("2006-01-02 15:04:05")).FontSize(12).Width(150).TextAlign(ui.Center).TextColor(colorInk)
						ui.Column(c).Width(86).Gap(0).Children(func() {
							ui.Text(c, logEventLabel(entry.Event)).FontSize(14).FontWeight(600)
							ui.Text(c, logKindLabel(entry.Kind)).FontSize(11).TextColor(colorMuted)
						})
						ui.Column(c).Grow(1).Gap(0).Children(func() {
							ui.Text(c, entry.Path).FontSize(13).SingleLine()
							ui.Text(c, entry.ClientIP).FontSize(11).TextColor(colorMuted).SingleLine()
						})
						resultChip(c, entry.Result)
					})
					if open {
						p.logDetail(c, entry)
					}
				})
			}
		})
		ui.Row(c).AlignItems(ui.Center).Gap(8).Padding(10, 0, 0, 0).Children(func() {
			ui.Text(c, p.pageCountText()).FontSize(12).TextColor(colorMuted).Grow(1)
			ui.Button(c, "较新一页").Disabled(p.busy || p.logIndex == 0).OnClick(p.newerLogs)
			ui.Button(c, "更早一页").Disabled(p.busy || p.logResults.Next == nil).OnClick(p.olderLogs)
		})
	}).Grow(1)
}

func (p *panel) logDetail(c *ui.Context, entry app.LogEntryDTO) {
	ui.Column(c).Padding(10, 12).Gap(3).Radius(6).Background(colorMist).Children(func() {
		detailRow(c, "请求", entry.Method+" "+entry.Path)
		detailRow(c, "HTTP 状态", strconv.Itoa(entry.Status))
		detailRow(c, "请求 ID", ternary(entry.RequestID != "", entry.RequestID, "旧记录未提供"))
		detailRow(c, "记录类别", logKindLabel(entry.Kind))
	})
}

func detailRow(c *ui.Context, label, value string) {
	ui.Row(c).Gap(10).Children(func() {
		ui.Text(c, label).FontSize(12).TextColor(colorMuted).Width(64)
		ui.Text(c, value).FontSize(12).Grow(1).SingleLine()
	})
}

func (p *panel) pageCountText() string {
	entries := len(p.logResults.Entries)
	if entries == 0 {
		return "0 条"
	}
	start := p.logIndex*100 + 1
	return "第 " + strconv.Itoa(start) + "–" + strconv.Itoa(start+entries-1) + " 条 · 每页最多 100 条"
}

func (p *panel) retentionRow(c *ui.Context) {
	ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
		ui.Text(c, "每卷 10 MiB，保留当前卷和最多 4 个历史卷。").FontSize(12).TextColor(colorMuted).Grow(1)
		ui.Button(c, "清空全部日志").Disabled(p.busy).OnClick(func() {
			p.ask("当前卷和所有历史卷都将清空，此操作不能撤销。", "确认清空", func() {
				p.run(func() func() {
					err := p.service.ClearLogs()
					return func() {
						if err == nil {
							p.logResults = app.LogPage{}
							p.logStarts = nil
							p.logIndex = 0
							p.logOpen = -1
							p.recent = nil
						}
						p.result(err, "已清空日志")
					}
				})
			})
		})
	})
}

func (p *panel) refreshLogs() {
	f, err := parseFilter(p.event, p.since, p.until)
	if err != nil {
		p.result(err, "")
		return
	}
	p.logFilter = f
	p.logStarts = []*accesslog.Cursor{nil}
	p.logIndex = 0
	p.logOpen = -1
	p.loadLogPage(f, nil)
}

func (p *panel) loadLogPage(f app.LogFilterDTO, cursor *accesslog.Cursor) {
	p.run(func() func() {
		page, err := p.service.GetLogs(f, cursor)
		return func() {
			if err == nil {
				p.logResults = page
				p.status.DroppedLogs = page.Dropped
			}
			p.result(err, "")
		}
	})
}

func (p *panel) olderLogs() {
	next := p.logResults.Next
	if next == nil {
		return
	}
	p.logStarts = append(p.logStarts, next)
	p.logIndex = len(p.logStarts) - 1
	p.logOpen = -1
	p.loadLogPage(p.logFilter, next)
}

func (p *panel) newerLogs() {
	if p.logIndex == 0 {
		return
	}
	p.logIndex--
	p.logOpen = -1
	p.loadLogPage(p.logFilter, p.logStarts[p.logIndex])
}

func (p *panel) refreshRecent() {
	p.run(func() func() {
		page, err := p.service.GetLogs(app.LogFilterDTO{}, nil)
		return func() {
			if err == nil {
				p.recent = recentEntries(page.Entries, 3)
			}
		}
	})
}

// recentEntries keeps one row per request, preferring its business action.
func recentEntries(entries []app.LogEntryDTO, limit int) []app.LogEntryDTO {
	positions := make(map[string]int)
	out := make([]app.LogEntryDTO, 0, limit)
	for _, e := range entries {
		if e.RequestID == "" {
			out = append(out, e)
		} else if at, ok := positions[e.RequestID]; ok {
			if e.Kind == "action" {
				out[at] = e
			}
			continue
		} else {
			positions[e.RequestID] = len(out)
			out = append(out, e)
		}
		if len(out) == limit {
			break
		}
	}
	return out
}

func entryIcon(event string) *ui.SVG {
	switch event {
	case "download":
		return iconDown
	case "upload":
		return iconUp
	case "login":
		return iconShield
	default:
		return iconNet
	}
}

func entrySummary(e app.LogEntryDTO) string {
	label := logEventLabel(e.Event)
	if e.Result == "failure" || e.Result == "reject" {
		label += "失败"
	}
	return label + " · " + e.Path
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

func (p *panel) aboutPage(c *ui.Context) {
	ui.Scroll(c.Key(p.page)).Grow(1).Children(func() {
		ui.Column(c).Gap(12).Children(func() {
			card(c, func() {
				ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
					ui.Image(c, p.brand).Width(40).Height(40)
					ui.Column(c).Gap(2).Children(func() {
						ui.Text(c, "OneTiny").FontSize(20).Bold()
						ui.Text(c, "选一个文件夹，发一个局域网地址。").FontSize(13).TextColor(colorMuted)
					})
				})
			})
			p.updateCard(c)
			card(c, func() {
				ui.Text(c, "访问日志位置").FontSize(17).Bold()
				ui.Text(c, p.status.AccessLogPath).FontSize(12).TextColor(colorMuted)
				ui.Text(c, "配置文件："+p.status.ConfigPath).FontSize(12).TextColor(colorMuted)
				ui.Button(c, "打开配置目录").AlignSelf(ui.Start).OnClick(func() { p.result(p.service.OpenConfigDir(), "") })
			})
		})
	})
}

func (p *panel) updateCard(c *ui.Context) {
	u := p.update
	version := u.CurrentVersion
	if version == "" {
		version = "开发版"
	}
	card(c, func() {
		kicker(c, "维护 / SOFTWARE UPDATE")
		ui.Text(c, "软件更新").FontSize(17).Bold()
		ui.Text(c, "当前版本 · "+version).FontSize(13)
		if u.Message != "" {
			ui.Text(c, u.Message).FontSize(12).TextColor(colorMuted)
		}
		if u.LatestVersion != "" {
			ui.Text(c, "最新版本："+u.LatestVersion).FontSize(12).TextColor(colorMuted)
		}
		if u.DownloadedPath != "" {
			ui.Text(c, u.DownloadedPath).FontSize(12).TextColor(colorMuted)
		}
		busy := p.updating || u.State == "installing"
		ui.Row(c).Gap(8).Children(func() {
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
