// Package app 负责把启动器的窗口、托盘和界面组装在一起。
package app

import (
	"log"
	"strings"
	"time"

	"fishlauncher/internal/apps"
	"fishlauncher/internal/components"
	"fishlauncher/internal/design"
	"fishlauncher/internal/launcher"
	"fishlauncher/internal/pages"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const defaultShortcut = "CmdOrCtrl+Space"

const (
	designWidth, designHeight    = 960, 540
	panelWidthShare              = 38
	minPanelWidth, maxPanelWidth = 560, 900
	trayClickGrace               = 300 * time.Millisecond
)

// FishLauncher 持有启动器的窗口、托盘、共享信号和两个页面。
type FishLauncher struct {
	inputPane     *pages.InputPane
	contentPane   *pages.ContentPane
	addEngineForm *pages.AddEngineForm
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
	// 默认搜索状态 + Query空字符串 时 ContentPane 显示的动作项：除默认模式外
	// 的搜索模式、添加书签，以及 Windows 上的系统动作。
	Actions *ui.Signal[[]launcher.ContentItem]
	// 搜索结果
	Results *ui.Signal[[]launcher.ContentItem]
	// 已安装应用目录：列表、搜索和图标缓存
	Apps *apps.Catalog
	// 当前显示器缩放，用于计算图标像素尺寸
	iconScale float64
	// 网页搜索使用的搜索引擎 Id
	SearchEngine *ui.Signal[string]
	// 内置和自定义搜索引擎
	Engines *ui.Signal[[]launcher.SearchEngine]
	// 是否正在显示添加搜索引擎表单
	AddingEngine *ui.Signal[bool]
	// ContentPane选择的ItemId
	Selected *ui.Signal[launcher.ItemId]
	// 面板窗口
	Panel *mygo.Window
	// 托盘图标；系统不支持时可能为 nil
	Tray *mygo.Tray
	// 托盘菜单里展示的快捷键
	Shortcut string
	// 是否正在真正退出，区分关闭窗口与隐藏面板
	Quitting bool
	// 最近一次失焦的时间，用于托盘点击防抖
	blurredAt time.Time
}

// NewLauncher 创建共享信号和页面。信号在 app 里创建，页面只持有它们的
// 指针，这样键盘导航、搜索结果和语言切换读写的是同一份状态。
func NewLauncher() *FishLauncher {
	query := ui.NewSignal("")
	searchMode := ui.NewSignal(launcher.DefaultMode)
	actions := ui.NewSignalFunc([]launcher.ContentItem(nil), nil)
	results := ui.NewSignalFunc([]launcher.ContentItem(nil), nil)
	selected := ui.NewSignal(launcher.ItemId(""))
	searchEngine := ui.NewSignal(launcher.DefaultSearchEngineId)
	engines := launcher.BuiltinSearchEngines()
	engines = append(engines, loadCustomEngines()...)
	engineSignal := ui.NewSignalFunc(engines, launcher.SearchEnginesEqual)
	adding := ui.NewSignal(false)
	launcher := &FishLauncher{
		Query:        query,
		SearchMode:   searchMode,
		Actions:      actions,
		Results:      results,
		Selected:     selected,
		SearchEngine: searchEngine,
		Engines:      engineSignal,
		AddingEngine: adding,
		Shortcut:     defaultShortcut,
		iconScale:    1,
	}
	launcher.Apps = apps.New(
		func(fn func()) { launcher.Panel.Update(fn) },
		func() float64 { return launcher.iconScale },
	)
	launcher.addEngineForm = pages.NewAddEngineForm(launcher.addSearchEngine, launcher.cancelAddEngine)
	launcher.contentPane = pages.NewContentPane(
		query, searchMode, searchEngine, engineSignal, actions, results, selected,
		launcher.Apps.Loading, adding, launcher.addEngineForm,
		launcher.activateItem, launcher.Apps.Icon,
	)
	launcher.inputPane = pages.NewInputPane(
		query, searchMode, searchEngine, engineSignal, adding,
		launcher.openAddEngine, launcher.cancelAddEngine,
		launcher.activateSelected, launcher.hide,
	)
	return launcher
}

// View 是窗口的根布局：搜索栏、分隔线、内容区。
func (l *FishLauncher) View() {
	l.watchResults()
	// 亚克力材质只从透明的根元素后面透出；没有材质时保留主题背景。
	c := ui.Current()
	vibrant := c.Vibrancy()
	c.Root().Style(style.Dynamic(func() style.Attr {
		if vibrant.Get() {
			return style.Background(style.Transparent)
		}
		return style.Attr{}
	}))
	ui.Column().Style(design.Page).Children(func() {
		l.inputPane.View()
		components.HorizontalSpacer()
		l.contentPane.View()
	})
}

// buildActionItems 按当前语言生成动作项。它是一个函数而不是变量，因为
// 语言切换后需要重新生成。
func buildActionItems() []launcher.ContentItem {
	return launcher.ActionItems()
}

// watchResults 按搜索模式生成结果：默认模式查应用，网页模式按 Enter 直接
// 打开浏览器，不在列表里生成建议行；其他模式暂未实现。
func (l *FishLauncher) watchResults() {
	type state struct {
		query   string
		mode    launcher.SearchMode
		version int
	}
	ui.Watch(
		func() state {
			return state{
				query:   l.Query.Get(),
				mode:    l.SearchMode.Get(),
				version: l.Apps.Version.Get(),
			}
		},
		func(s state, _ state) {
			var items []launcher.ContentItem
			if s.mode == launcher.ModeApps {
				items = l.Apps.Search(s.query, s.mode)
			}
			l.Results.Set(items)
		},
	)
}

// panelSize 按显示器工作区的比例计算面板大小，并夹在最小与最大宽度之间；
// 宽高比固定为设计稿的 960:540。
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

// Show 把面板放到鼠标所在显示器并居中显示，同时把焦点交还搜索框。
func (launcher *FishLauncher) Show() {
	// 多显示器下跟随鼠标，而不是固定主屏。
	display := mygo.Screen.DisplayNearestPoint(mygo.Screen.CursorScreenPoint())
	w, h := panelSize(display)
	launcher.Panel.SetSize(w, h)
	// 屏幕居中
	bound := display.Bounds
	launcher.Panel.SetPosition(bound.X+(bound.Width-w)/2, bound.Y+(bound.Height-h)/2)
	launcher.iconScale = display.ScaleFactor
	launcher.Apps.RefreshIfStale()
	launcher.Panel.Show()
	// 先显示再聚焦：窗口隐藏时聚焦输入框可能沿用旧的文本输入状态，
	// 重新显示后再聚焦更可靠。
	launcher.inputPane.Focus()
	launcher.Panel.Invalidate()
}

// hide 隐藏面板并保留当前查询、模式与选中项；重新打开时继续上一次的
// 搜索。需要清空或退出时由 Escape 的处理决定。
func (launcher *FishLauncher) hide() {
	launcher.Panel.Hide()
}

// Toggle 切换面板的显示状态，供全局快捷键和托盘使用。
func (launcher *FishLauncher) Toggle() {
	if launcher.Panel.IsVisible() {
		launcher.hide()
	} else {
		launcher.Show()
	}
}

// hideOnBlur 在面板失去焦点时隐藏它，并记下时间供托盘点击判断。
func (launcher *FishLauncher) hideOnBlur() {
	launcher.blurredAt = time.Now()
	launcher.hide()
}

// Ready 在应用就绪后创建窗口、注册快捷键与托盘，填充动作项，并启动应用
// 列表的加载和刷新。
func (launcher *FishLauncher) Ready() {
	w, h := panelSize(mygo.Screen.PrimaryDisplay())
	// 隐藏创建：首次显示由 Show 负责定位和聚焦。无边框、透明加亚克力，
	// 是一个悬浮的启动面板而不是普通窗口。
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
	// 关闭按钮不退出应用；真正退出时 Quitting 已置位，才放行。
	launcher.Panel.OnClose(func(event *mygo.CloseEvent) {
		if launcher.Quitting {
			return
		}
		event.PreventDefault()
		launcher.hide()
	})
	launcher.Panel.OnBlur(launcher.hideOnBlur)
	// 全局快捷键在应用隐藏时也要生效，所以注册在窗口而不是元素上。
	mygo.GlobalShortcut.Register(defaultShortcut, launcher.Toggle)
	// 窗口就绪后语言已经确定，这时才生成动作项；之后随语言切换重建。
	launcher.Actions.Set(buildActionItems())
	mygo.App.OnLocaleChanged(func(string) { launcher.Actions.Set(buildActionItems()) })
	launcher.setUpTray()
	// 应用列表启动时读一次，之后由定时器刷新（MyGo 没有安装/卸载事件）。
	launcher.Apps.Load()
	go launcher.Apps.Poll()
	// 自定义引擎的图标要等面板存在后再异步回到主线程更新。
	launcher.refreshCustomEngineIcons()
}

// activateSelected 处理输入框的 Enter：网页模式直接用默认浏览器搜索，
// 其余模式激活列表中的选中项。
func (l *FishLauncher) activateSelected() {
	if l.SearchMode.Peek() == launcher.ModeWeb {
		query := strings.TrimSpace(l.Query.Peek())
		if query == "" {
			return
		}
		engine := launcher.FindSearchEngine(l.Engines.Peek(), l.SearchEngine.Peek())
		target := engine.SearchURL(query)
		// 隐藏前取 UI 上下文，隐藏后仍用它交给系统浏览器打开。
		context := ui.Current()
		l.hide()
		context.OpenURL(target)
		return
	}
	l.contentPane.ActivateSelected()
}

// activateItem 启动选中的应用，或执行动作项对应的系统动作。
func (l *FishLauncher) activateItem(item launcher.ContentItem) {
	// 点击行会让列表拿到焦点；处理完把焦点还给搜索框，继续输入。
	defer func() {
		if l.inputPane != nil {
			l.inputPane.Focus()
		}
	}()
	// 搜索模式动作只切换模式，不隐藏面板；输入框继续持有焦点。
	for _, mode := range launcher.AllModes {
		if item.Id == launcher.ActionModeId(mode) {
			l.SearchMode.Set(mode)
			return
		}
	}
	// 系统动作不是应用，先按 ID 分发；打开前同样先隐藏面板。
	switch item.Id {
	case launcher.ActionControlPanel:
		l.hide()
		openSystemTool("control.exe")
		return
	case launcher.ActionTaskManager:
		l.hide()
		openSystemTool("taskmgr.exe")
		return
	case launcher.ActionSettings:
		l.hide()
		openSystemSettings("ms-settings:")
		return
	}
	app, ok := l.Apps.App(item.Id)
	if !ok {
		return
	}
	// 先隐藏面板，把键盘焦点还给原来的应用，再启动。
	l.hide()
	if err := mygo.Shell.LaunchApp(app); err != nil {
		log.Print("launch app: ", err)
	}
}
