package gui

import (
	"github.com/egoist/mygo/ui"
	"github.com/tcp404/OneTiny/resource"
)

// Icons are parsed once at startup: the SVG parser is not for every frame.
var (
	iconHome     = loadIcon("home")
	iconShield   = loadIcon("shield")
	iconLog      = loadIcon("log")
	iconInfo     = loadIcon("info")
	iconFolder   = loadIcon("folder")
	iconNet      = loadIcon("net")
	iconArrow    = loadIcon("arrow")
	iconOut      = loadIcon("out")
	iconCopy     = loadIcon("copy")
	iconFile     = loadIcon("file")
	iconUp       = loadIcon("up")
	iconDown     = loadIcon("down")
	iconPower    = loadIcon("power")
	iconCalendar = loadIcon("calendar")
)

func loadIcon(name string) *ui.SVG {
	data, err := resource.FS.ReadFile("icons/" + name + ".svg")
	if err != nil {
		panic("gui: embedded icon " + name + ": " + err.Error())
	}
	return ui.MustParseSVG(data)
}
