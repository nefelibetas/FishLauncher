// Package app 负责把启动器的窗口、托盘和界面组装在一起。
package app

import (
	"time"

	"fishlauncher/internal/components"
	"fishlauncher/internal/design"
	"fishlauncher/internal/launcher"
	"fishlauncher/internal/pages"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const defaultShortcut = "CmdOrCtrl+Space"

const (
	designWidth, designHeight    = 960, 540
	panelWidthShare              = 38
	minPanelWidth, maxPanelWidth = 560, 900
	trayClickGrace               = 300 * time.Millisecond
)

type FishLauncher struct {
	inputPane   *pages.InputPane
	contentPane *pages.ContentPane
	// 共享搜索状态
	// SearchMode为默认，Query为空字符串 -> ContentPane显示渲染Actions
	//
	// SearchMode为默认，Query非空字符串 -> ContentPane显示默认SearchMode的搜索结果
	//
	// SearchMode非默认，Query为空字符串 -> InputPane需要增加对应搜索图标以及合理控件，ContentPane显示空态
	//
	// SearchMode非默认，Query非空字符串 -> InputPane同上，ContentPane显示搜索结果
	Query      *ui.Signal[string]
	SearchMode *ui.Signal[launcher.SearchMode]
	// 默认搜索状态 + Query空字符串 时ContentPane显示的可选应用，当前有：AllModes(渲染时除去默认)、添加书签、书签
	Actions *ui.Signal[[]launcher.ContentItem]
	// 搜索结果
	Results *ui.Signal[[]launcher.ContentItem]
	// ContentPane选择的ItemId
	Selected  *ui.Signal[launcher.ItemId]
	Loading   *ui.Signal[bool]
	Panel     *mygo.Window
	Tray      *mygo.Tray
	Shortcut  string
	Quitting  bool
	blurredAt time.Time
	Hide      func()
}

func NewLauncher() *FishLauncher {
	query := ui.NewSignal("")
	searchMode := ui.NewSignal(launcher.DefaultMode)
	actions := ui.NewSignalFunc([]launcher.ContentItem(nil), nil)
	results := ui.NewSignalFunc([]launcher.ContentItem(nil), nil)
	selected := ui.NewSignal(launcher.ItemId(""))
	loading := ui.NewSignal(false)
	launcher := &FishLauncher{
		Query:       query,
		SearchMode:  searchMode,
		Actions:     actions,
		Results:     results,
		Selected:    selected,
		Loading:     loading,
		inputPane:   pages.NewInputPane(query, searchMode),
		contentPane: pages.NewContentPane(query, searchMode, actions, results, selected),
	}
	launcher.Hide = func() { launcher.Panel.Hide() }
	return launcher
}

func (launcher *FishLauncher) View() {
	ui.Column().Style(design.Page).Children(func() {
		launcher.inputPane.View()
		components.HorizontalSpacer()
		launcher.contentPane.View()
	})
}

// buildActionItems 按当前语言生成动作项。它是一个函数而不是变量，因为
// 语言切换后需要重新生成。
func buildActionItems() []launcher.ContentItem {
	return launcher.ActionItems()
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
	launcher.inputPane.Focus()
	launcher.Panel.Show()
}

func (launcher *FishLauncher) Toggle() {
	if launcher.Panel.IsVisible() {
		launcher.Panel.Hide()
	} else {
		launcher.Show()
	}
}

func (launcher *FishLauncher) hideOnBlur() {
	launcher.blurredAt = time.Now()
	launcher.Panel.Hide()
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
	launcher.Panel.OnBlur(launcher.hideOnBlur)
	mygo.GlobalShortcut.Register(defaultShortcut, launcher.Toggle)
	// 窗口就绪后语言已经确定，这时才生成动作项；之后随语言切换重建。
	launcher.Actions.Set(buildActionItems())
	mygo.App.OnLocaleChanged(func(string) { launcher.Actions.Set(buildActionItems()) })
	launcher.setUpTray()
}
