package gui

import (
	"github.com/egoist/mygo"
	"time"
)

type DialogAdapter interface {
	ChooseDirectory(current string) (string, error)
	ChooseExportPath() (string, error)
	OpenConfigDir() error
	OpenURL(url string) error
}

type nativeDialogs struct {
	window    *mygo.Window
	configDir string
}

func (d *nativeDialogs) ChooseDirectory(current string) (string, error) {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: d.window, Title: "选择共享目录", ButtonLabel: "选择", Directory: true, DefaultPath: current})
	if err != nil || len(paths) == 0 {
		return "", err
	}
	return paths[0], nil
}
func (d *nativeDialogs) ChooseExportPath() (string, error) {
	return mygo.Dialog.Save(mygo.SaveDialogOptions{Parent: d.window, Title: "导出访问日志", ButtonLabel: "导出", DefaultPath: "onetiny-access-" + time.Now().Format("20060102-150405") + ".csv", Filters: []mygo.FileFilter{{Name: "CSV 文件", Extensions: []string{"csv"}}}, CreateDirectories: true})
}
func (d *nativeDialogs) OpenConfigDir() error     { return mygo.Shell.OpenPath(d.configDir) }
func (d *nativeDialogs) OpenURL(url string) error { return mygo.Shell.OpenExternal(url) }
func (d *nativeDialogs) confirm(title, message, action string) (bool, error) {
	result, err := mygo.Dialog.Message(mygo.MessageOptions{Parent: d.window, Type: mygo.MessageWarning, Title: title, Message: message, Buttons: []string{"取消", action}, DefaultButton: 0, CancelButton: 0})
	return result.Button == 1, err
}
