// Package pages 保存启动器的原生界面页面。
package pages

import (
	"math"

	"fishlauncher/internal/design"
	"fishlauncher/internal/icons"
	"fishlauncher/internal/launcher"
	"fishlauncher/locales"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// InputPane 是搜索栏：模式图标、查询输入框，以及网页模式下的搜索引擎
// 选择器。查询、模式与选中引擎都由 app 的信号驱动。
type InputPane struct {
	// input 是搜索输入框本身，保存它以便窗口显示时聚焦、隐藏时直接清空
	// 编辑器里的文本，而不只依赖信号绑定。
	input        *ui.TextInputElement
	query        *ui.Signal[string]
	searchMode   *ui.Signal[launcher.SearchMode]
	searchEngine *ui.Signal[string]
	// onSubmit 是 Enter 的处理函数，由 app 决定当前模式要做什么。
	onSubmit func()
	// onExit 是默认模式且查询为空时退出启动器的行为。
	onExit func()
}

// NewInputPane 连接 app 持有的查询、搜索模式和搜索引擎信号，并接收 Enter
// 的处理函数。
func NewInputPane(
	query *ui.Signal[string],
	searchMode *ui.Signal[launcher.SearchMode],
	searchEngine *ui.Signal[string],
	onSubmit func(),
	onExit func(),
) *InputPane {
	return &InputPane{
		query:        query,
		searchMode:   searchMode,
		searchEngine: searchEngine,
		onSubmit:     onSubmit,
		onExit:       onExit,
	}
}

// View 是搜索栏：左侧是返回箭头（非默认模式时）与模式图标，中间是输入框，
// 网页模式下输入框右侧还有搜索引擎选择器。输入框始终保持焦点，↑/↓ 由
// ContentPane 的窗口快捷键处理。
func (inputPane *InputPane) View() ui.Element {
	return ui.Row().
		Style(design.SearchBar).
		Children(func() {
			ui.Row().Style(design.SearchPrefix).Children(func() {
				ui.Show(inputPane.offDefaultMode, func() {
					ui.Icon(icons.Back).Style(design.SearchIcon).OnClick(func() {
						inputPane.searchMode.Set(launcher.DefaultMode)
					})
				})
				ui.Icon(inputPane.modeIcon).Style(design.SearchIcon)
			})
			inputPane.input = ui.TextInput(inputPane.query).
				Placeholder(inputPane.placeholder).
				OnSubmit(func() {
					if inputPane.onSubmit != nil {
						inputPane.onSubmit()
					}
				})
			inputPane.input.Label(locales.Search)
			inputPane.input.Style(design.SearchInput)
			// Escape 由窗口快捷键处理：输入框先拿到它，若输入框不消费，
			// 搜索模式选择器之类的浮层会先关闭，最后才轮到这里的逻辑。
			ui.Shortcut(0, ui.KeyEscape, inputPane.escape)
			ui.Show(inputPane.isWebSearchMode, func() {
				inputPane.searchEngineSelect()
			})
		})
}

// searchEngineSelect 是网页模式下的搜索引擎选择器。选项关闭时把焦点还给
// 输入框，保证选完引擎可以直接继续输入。
func (inputPane *InputPane) searchEngineSelect() ui.Element {
	// open 由选择器在展开和关闭时写入，下面的 Watch 用关闭时机恢复焦点。
	open := ui.NewSignal(false)
	// 选中值存的是引擎 Id 而不是展示名，所以用无外观的 SelectBase
	// 自己渲染图标、名称和箭头。
	selectParts := ui.SelectBaseOpen(inputPane.searchEngine, open)
	// 触发器绑定 searchEngine 信号：切换引擎后图标和名称一起更新。
	selectParts.Trigger.
		Label(locales.SearchEngine).
		Style(design.SearchEngineTrigger).
		Children(func() {
			ui.Icon(func() *ui.SVG {
				return launcher.SearchEngineByID(inputPane.searchEngine.Get()).Icon
			}).Style(design.SearchEngineIcon, style.TextColor(func() style.Color {
				return launcher.SearchEngineByID(inputPane.searchEngine.Get()).IconColor
			}))
			ui.Text(func() string {
				return launcher.SearchEngineByID(inputPane.searchEngine.Get()).Name
			}).Style(design.SearchEngineText)
			ui.Icon(icons.ChevronDown).Style(design.SearchEngineChevron)
		})
	// 选项在展开时才构建；Item 的值是引擎 Id，选中后写回 searchEngine。
	selectParts.Popup(func(panel ui.Element) {
		panel.Style(design.SearchEngineMenu)
		for _, engine := range launcher.SearchEngines {
			selectParts.Item(engine.Id).
				Label(engine.Name).
				Style(design.SearchEngineOption).
				Children(func() {
					ui.Icon(engine.Icon).
						Style(design.SearchEngineOptionIcon, style.TextColor(engine.IconColor))
					ui.Text(engine.Name)
				})
		}
	})
	// 选项关闭时（选择完成或 Escape）把焦点还给输入框，选完可以继续打字。
	ui.Watch(
		func() bool { return open.Get() },
		func(isOpen, _ bool) {
			if !isOpen {
				inputPane.input.Focus()
			}
		},
	)
	return selectParts.Trigger
}

// isWebSearchMode 报告当前是否为网页搜索模式；只有该模式显示引擎选择器。
func (inputPane *InputPane) isWebSearchMode() bool {
	return inputPane.searchMode.Get() == launcher.ModeWeb
}

// placeholder 返回输入框的占位文本：网页模式提示按 Enter 搜索，其余模式
// 使用普通的搜索提示。它是一个绑定，模式变化时随之更新。
func (inputPane *InputPane) placeholder() string {
	if inputPane.isWebSearchMode() {
		return locales.WebSearchPlaceholder()
	}
	return locales.Search()
}

// offDefaultMode 报告当前搜索模式是否不是默认模式；不是时在模式图标左侧显示返回箭头。
func (inputPane *InputPane) offDefaultMode() bool {
	return inputPane.searchMode.Get() != launcher.DefaultMode
}

// modeIcon 返回当前搜索模式对应的图标，未知模式回退到放大镜。
func (inputPane *InputPane) modeIcon() *ui.SVG {
	return launcher.ModeIcon(inputPane.searchMode.Get())
}

// Focus 把键盘焦点交给搜索输入框。
func (inputPane *InputPane) Focus() {
	inputPane.input.Focus()
}

// Clear 立即清空输入框的文本和查询信号。Escape 清空查询时直接改编辑器，
// 不依赖信号绑定下一帧才刷新。
func (inputPane *InputPane) Clear() {
	inputPane.query.Set("")
	if inputPane.input != nil && inputPane.input.Valid() {
		inputPane.input.ReplaceText(0, math.MaxInt, "")
	}
}

// escape 按当前模式和查询决定 Escape 的行为：有查询先清空；没有查询时，
// 非默认模式退回默认模式，默认模式退出启动器。
func (inputPane *InputPane) escape() {
	if inputPane.query.Peek() != "" {
		inputPane.Clear()
		return
	}
	if inputPane.searchMode.Peek() != launcher.DefaultMode {
		inputPane.searchMode.Set(launcher.DefaultMode)
		return
	}
	if inputPane.onExit != nil {
		inputPane.onExit()
	}
}
