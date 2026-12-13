package gui

import (
	"log"
	"runtime"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	appsvc "github.com/tcp404/OneTiny/internal/app"
	"github.com/tcp404/OneTiny/internal/version"
	"github.com/tcp404/OneTiny/resource"
)

type Dependencies struct {
	AppService *appsvc.Service
	ConfigDir  string
}

func Run(deps Dependencies) error {
	desktop := mygo.App
	desktop.SetName("OneTiny")
	desktop.SetVersion(version.Version)
	if !desktop.RequestSingleInstanceLock() {
		return nil
	}
	appIcon, err := resource.FS.ReadFile("logo/logo.png")
	if err != nil {
		return err
	}
	dialogs := &nativeDialogs{configDir: deps.ConfigDir}
	service := NewService(deps.AppService, dialogs)
	p, err := newPanel(service)
	if err != nil {
		return err
	}
	var win *mygo.Window
	var quitting, asking bool // accessed only on the main thread
	show := func() {
		if win != nil {
			win.Show()
			win.Focus()
		}
	}
	desktop.OnSecondInstance(func([]string, string) { show() })
	desktop.OnActivate(func(visible bool) {
		if !visible {
			show()
		}
	})
	desktop.OnBeforeQuit(func(e *mygo.QuitEvent) {
		if quitting || e.SessionEnding {
			quitting = true
			return
		}
		if p.busy || asking {
			e.PreventDefault()
			show()
			return
		}
		if !p.status.Running {
			quitting = true
			return
		}
		e.PreventDefault()
		show()
		asking = true
		go func() {
			ok, err := dialogs.confirm("退出 OneTiny", "共享服务仍在运行，退出会停止共享。", "停止共享并退出")
			win.Update(func() {
				asking = false
				if err != nil {
					p.notice = err.Error()
				}
				if ok && err == nil {
					quitting = true
					desktop.Quit()
				}
			})
		}()
	})
	desktop.OnQuitCanceled(func() { quitting = false })
	desktop.OnQuit(service.shutdown)
	desktop.WhenReady(func() {
		win = mygo.NewWindow(mygo.WindowOptions{Title: "OneTiny", Width: 1080, Height: 760, MinWidth: 920, MinHeight: 640, TitleBarStyle: mygo.TitleBarHiddenInset, Content: ui.View(p.view)})
		dialogs.window = win
		p.launch = func(work func() func()) { go func() { done := work(); win.Update(done) }() }
		p.refreshRecent()
		service.setQuitForUpdate(func() { mygo.RunOnMain(func() { quitting = true; desktop.Quit() }) })
		_ = win.SetIcon(appIcon)
		_ = desktop.Dock.SetIcon(appIcon)
		menu := mygo.NewMenu([]*mygo.MenuItem{
			{Label: "打开面板", Click: func(*mygo.MenuItem, *mygo.Window) { show() }}, mygo.Separator(), {Label: "退出", Role: mygo.RoleQuit},
		})
		opts := mygo.TrayOptions{ID: "onetiny", ToolTip: "OneTiny", Icon: appIcon}
		if runtime.GOOS == "linux" {
			opts.Menu = menu
		} // AppIndicator requires an attached menu.
		tray, trayErr := mygo.NewTray(opts)
		if trayErr != nil {
			log.Printf("系统托盘不可用: %v", trayErr)
		} else {
			tray.OnClick(show)
			if runtime.GOOS != "linux" {
				tray.OnRightClick(func() { tray.SetMenu(menu); tray.PopUpMenu(); tray.SetMenu(nil) })
			}
		}
		win.OnClose(func(e *mygo.CloseEvent) {
			if quitting {
				return
			}
			e.PreventDefault()
			if trayErr == nil {
				win.Hide()
			} else {
				go desktop.Quit()
			}
		})
		p.checkUpdate()
	})
	return desktop.Run()
}
