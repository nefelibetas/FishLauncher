// Package app wires the launcher's window, tray, and UI together.
package app

import (
	"fishlauncher/internal/components"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const defaultShortcut = "CmdOrCtrl+Space"

const (
	designWidth, designHeight    = 960, 540
	panelWidthShare              = 38
	minPanelWidth, maxPanelWidth = 560, 900
)

type FishLauncher struct {
	inputPane *components.InputPane
	Panel     *mygo.Window
	Tray      *mygo.Tray
	Shortcut  string
	Quitting  bool
	Hide      func()
}

var (
	pageStyle = style.Of(
		style.Width(style.Fill),
		style.Height(style.Fill),
		style.Padding(12, 16),
	)
)

func NewLauncher() *FishLauncher {
	launcher := &FishLauncher{
		inputPane: components.NewInputPane(),
	}
	launcher.Hide = func() { launcher.Panel.Hide() }
	return launcher
}

func (launcher *FishLauncher) View() {
	ui.Column().Style(pageStyle).Children(func() {
		launcher.inputPane.View()
		components.HorizontalSpacer()
	})
}

// 动态获取大小
func panelSize(d mygo.Display) (int, int) {
	// 拿不到实际数据时，走默认值
	if d.WorkArea.Width <= 0 || d.WorkArea.Height <= 0 {
		return designWidth, designHeight
	}
	// 计算宽高比例
	w := d.WorkArea.Width * panelWidthShare / 100
	w = min(max(w, minPanelWidth), maxPanelWidth)
	h := w * designHeight / designWidth
	if maxH := d.WorkArea.Height; h > maxH {
		h = maxH
		w = h * designWidth / designHeight
	}
	return w, h
}

func (launcher *FishLauncher) Show() {
	display := mygo.Screen.DisplayNearestPoint(mygo.Screen.CursorScreenPoint())
	w, h := panelSize(display)
	launcher.Panel.SetSize(w, h)
	// 屏幕居中
	bound := display.Bounds
	launcher.Panel.SetPosition(bound.X+(bound.Width-w)/2, bound.Y+(bound.Height-h)/2)
	launcher.Panel.Show()
}

func (launcher *FishLauncher) Toggle() {
	if launcher.Panel.IsVisible() {
		launcher.Panel.Hide()
	} else {
		launcher.Show()
	}
}

func (launcher *FishLauncher) Ready() {
	w, h := panelSize(mygo.Screen.PrimaryDisplay())
	launcher.Panel = mygo.NewWindow(mygo.WindowOptions{
		Title:             "FishLauncher",
		Panel:             true,
		Hidden:            true,
		Frameless:         true,
		Transparent:       true,
		Vibrancy:          mygo.VibrancyAcrylic,
		CornerRadius:      16,
		DisableResize:     true,
		DisableFullScreen: true,
		DisableMinimize:   true,
		DisableMaximize:   true,
		Width:             w,
		Height:            h,
		Content:           ui.View(launcher.View),
	})
	launcher.Panel.OnClose(func(event *mygo.CloseEvent) {
		if launcher.Quitting {
			return
		}
		event.PreventDefault()
		launcher.Panel.Hide()
	})
	launcher.Panel.OnBlur(launcher.Panel.Hide)
	mygo.GlobalShortcut.Register(defaultShortcut, launcher.Toggle)
	launcher.setUpTray()
}
