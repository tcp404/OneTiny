package gui

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui"
)

// The panel follows the wireframe's雾蓝 palette: a paper background, white
// surfaces, a deep navy hero and cobalt actions.
var (
	colorBG            = ui.Hex("#f2f4f8")
	colorMist          = ui.Hex("#f5f7fb")
	colorSurface       = ui.Hex("#ffffff")
	colorInk           = ui.Hex("#1d293d")
	colorMuted         = ui.Hex("#556478")
	colorLine          = ui.Hex("#d6dee8")
	colorEdge          = ui.Hex("#bcc8d7")
	colorDeep          = ui.Hex("#203451")
	colorAction        = ui.Hex("#315ac7")
	colorActionHover   = ui.Hex("#2447a5")
	colorSoft          = ui.Hex("#eaf1ff")
	colorSelected      = ui.Hex("#dce8ff")
	colorOnDark        = ui.Hex("#c1d1e6")
	colorHairline      = ui.Hex("#61738c")
	colorSuccess       = ui.Hex("#246449")
	colorSuccessBG     = ui.Hex("#e5f3e9")
	colorDanger        = ui.Hex("#9f382f")
	colorDangerBG      = ui.Hex("#fbece9")
	colorWarning       = ui.Hex("#825208")
	colorWarningBG     = ui.Hex("#fff6e3")
	colorOffBG         = ui.Hex("#eceff3")
	colorPowerOn       = ui.Hex("#315ac7")
	colorPowerOnInner  = ui.Hex("#6d8ee8")
	colorPowerOnWash   = ui.RGBA(49, 90, 199, 0.13)
	colorPowerOnOuter  = ui.RGBA(138, 166, 246, 0.5)
	colorPowerOnGlow   = ui.RGBA(49, 90, 199, 0.5)
	colorPowerOff      = ui.Hex("#4d5c72")
	colorPowerOffInner = ui.Hex("#7b8a9e")
	colorPowerOffWash  = ui.RGBA(77, 92, 114, 0.1)
	colorPowerOffOuter = ui.RGBA(138, 155, 179, 0.34)
	colorPowerOffIcon  = ui.Hex("#dbe3ef")
	colorDeepSoft      = ui.Hex("#eaf1ff")
)

func panelTheme() *ui.Theme {
	t := ui.LightTheme()
	t.Background = colorBG
	t.Surface = colorSurface
	t.SurfaceHover = colorSoft
	t.SurfacePressed = colorSelected
	t.Border = colorLine
	t.Text = colorInk
	t.TextMuted = colorMuted
	t.Accent = colorAction
	t.AccentHover = colorActionHover
	t.AccentPressed = colorActionHover
	t.AccentText = colorSurface
	t.Danger = colorDanger
	t.Success = colorSuccess
	t.Warning = colorWarning
	t.Focus = ui.Hex("#4268bd")
	t.Radius = 7
	t.Spacing = 4
	return t
}

// card is the white surface the wireframe uses for every section.
func card(c *ui.Context, fn func()) ui.Element {
	return ui.Column(c).Padding(18).Gap(12).Radius(10).Background(colorSurface).Border(1, colorLine).Children(fn)
}

func kicker(c *ui.Context, text string) {
	ui.Text(c, text).FontSize(10).LetterSpacing(1.2).FontWeight(650).TextColor(colorMuted)
}

func pageTitle(c *ui.Context, title string) {
	ui.Text(c, title).FontSize(32).Bold().LetterSpacing(-1.7)
}

// textLink is a quiet action that reads as a link with an optional icon.
func textLink(c *ui.Context, label string, icon *ui.SVG) ui.Element {
	return ui.Row(c).Gap(6).AlignItems(ui.Center).Cursor(ui.CursorPointer).Children(func() {
		if icon != nil {
			ui.Icon(c, icon).TextColor(colorAction).FontSize(13)
		}
		ui.Text(c, label).FontSize(13).FontWeight(600).TextColor(colorAction)
	})
}

func statusBadge(c *ui.Context, running bool) ui.Element {
	label, background, foreground := "共享中", colorSoft, colorAction
	if !running {
		label, background, foreground = "已停止", colorOffBG, colorMuted
	}
	return ui.Row(c).AlignItems(ui.Center).Gap(6).Padding(3, 10).Radius(20).Background(background).Children(func() {
		ui.Box(c).Width(6).Height(6).Radius(3).Background(foreground)
		ui.Text(c, label).FontSize(12).FontWeight(600).TextColor(foreground)
	})
}

func resultChip(c *ui.Context, result string) {
	label, background, foreground := logResultLabel(result), colorMist, colorMuted
	if result == "failure" || result == "reject" {
		background, foreground = colorDangerBG, colorDanger
	}
	ui.Text(c, label).FontSize(12).Padding(3, 8).Radius(5).Background(background).TextColor(foreground)
}

func logEventLabel(event string) string {
	switch event {
	case "access":
		return "访问"
	case "download":
		return "下载"
	case "upload":
		return "上传"
	case "login":
		return "登录"
	case "reject":
		return "拒绝"
	case "error":
		return "错误"
	default:
		return event
	}
}

func logResultLabel(result string) string {
	switch result {
	case "success":
		return "成功"
	case "failure":
		return "失败"
	case "reject":
		return "拒绝"
	case "redirect":
		return "重定向"
	case "not_modified":
		return "未修改"
	default:
		return result
	}
}

func logKindLabel(kind string) string {
	switch kind {
	case "action":
		return "业务动作"
	case "http":
		return "HTTP 请求"
	default:
		return "旧记录"
	}
}

func userHomeDir() (string, error) { return os.UserHomeDir() }

// displayRoot shortens the home directory in paths shown to the user.
func displayRoot(path string) string {
	home, err := userHomeDir()
	if err != nil || home == "" {
		return path
	}
	if path == home {
		return "~"
	}
	if strings.HasPrefix(path, home+string(filepath.Separator)) {
		return "~" + path[len(home):]
	}
	return path
}
