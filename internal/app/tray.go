package app

import (
	"log"

	"fishlauncher/locales"

	"github.com/egoist/mygo"
)

func (launcher *FishLauncher) setUpTray() {
	var err error
	launcher.Tray, err = mygo.NewTray(mygo.TrayOptions{Icon: trayIcon(), IconIsTemplate: true, ToolTip: "FishLauncher"})
	if err != nil {
		log.Print("no tray icon: ", err)
		return
	}
	launcher.refreshTrayMenu()
	mygo.App.OnWillQuit(func(e *mygo.QuitEvent) { launcher.Tray.Destroy() })
	mygo.App.OnLocaleChanged(func(string) { launcher.refreshTrayMenu() })
}

// refreshTrayMenu says the tray menu in the app's language. Menus set once
// do not follow a language change, so the listener in setUpTray calls it
// again.
func (launcher *FishLauncher) refreshTrayMenu() {
	launcher.Tray.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
		{Label: locales.Open(), Accelerator: launcher.Shortcut, Click: func(item *mygo.MenuItem, win *mygo.Window) { launcher.Show() }},
		{Label: locales.Settings(), Click: func(item *mygo.MenuItem, win *mygo.Window) {}},
		{Role: mygo.RoleQuit},
	}))
}
