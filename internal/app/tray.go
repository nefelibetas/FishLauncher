package app

import (
	"log"
	"runtime"
	"time"

	"koi/locales"

	"github.com/egoist/mygo"
)

// setUpTray 创建托盘图标并注册点击、菜单与语言切换时的重建；系统不支持
// 托盘时只记录日志，应用其余部分照常运行。
func (launcher *Launcher) setUpTray() {
	var err error
	launcher.Tray, err = mygo.NewTray(mygo.TrayOptions{
		ID:             "xyz.bridgefish.koi",
		Icon:           trayIcon(),
		IconIsTemplate: runtime.GOOS == "darwin",
		ToolTip:        "Koi",
	})
	if err != nil {
		log.Print("no tray icon: ", err)
		return
	}
	launcher.Tray.OnClick(launcher.onTrayClick)
	launcher.refreshTrayMenu()
	mygo.App.OnWillQuit(func(e *mygo.QuitEvent) { launcher.Tray.Destroy() })
	mygo.App.OnLocaleChanged(func(string) { launcher.refreshTrayMenu() })
}

// onTrayClick 切换面板的显示状态。点击托盘图标时，面板会先失焦，
// 点击事件随后才到达；刚失焦后的这次点击正是把面板关掉的那一下，
// 应保持关闭，而不是重新打开。
func (launcher *Launcher) onTrayClick() {
	if launcher.Panel.IsVisible() {
		launcher.hide()
		return
	}
	if time.Since(launcher.blurredAt) < trayClickGrace {
		launcher.blurredAt = time.Time{}
		return
	}
	launcher.Show()
}

// refreshTrayMenu 按应用语言设置托盘菜单。常驻菜单不会跟随语言切换，
// 所以 setUpTray 里的监听器会重新调用它。
func (launcher *Launcher) refreshTrayMenu() {
	launcher.Tray.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
		{Label: locales.Open(), Accelerator: launcher.Shortcut, Click: func(item *mygo.MenuItem, win *mygo.Window) { launcher.Show() }},
		{Label: locales.Settings(), Click: func(item *mygo.MenuItem, win *mygo.Window) { launcher.openSettings() }},
		{Role: mygo.RoleQuit},
	}))
}
