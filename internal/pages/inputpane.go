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

// InputPane 是搜索栏：页面图标、查询输入框，以及网页模式下的搜索引擎
// 选择器。查询、页面状态、引擎列表与选中引擎都由 app 的信号驱动。
type InputPane struct {
	// input 是搜索输入框本身，保存它以便窗口显示时聚焦、隐藏时直接清空
	// 编辑器里的文本，而不只依赖信号绑定。
	input          *ui.TextInputElement
	query          *ui.Signal[string]
	pageState      *ui.Signal[launcher.PageState]
	searchEngine   *ui.Signal[string]
	engines        *ui.Signal[[]launcher.SearchEngine]
	adding         *ui.Signal[bool]
	addingBookmark *ui.Signal[bool]
	// onAddEngine 打开添加搜索引擎表单；onCancelAdd 关闭它。
	onAddEngine         func()
	onCancelAdd         func()
	onCancelAddBookmark func()
	// onSubmit 是 Enter 的处理函数，由 app 决定当前模式要做什么。
	onSubmit func()
	// onExit 是主页根页面且查询为空时退出启动器的行为。
	onExit func()
}

// NewInputPane 连接 app 持有的查询、页面状态和搜索引擎信号，并接收 Enter
// 的处理函数。
func NewInputPane(
	query *ui.Signal[string],
	pageState *ui.Signal[launcher.PageState],
	searchEngine *ui.Signal[string],
	engines *ui.Signal[[]launcher.SearchEngine],
	adding *ui.Signal[bool],
	addingBookmark *ui.Signal[bool],
	onAddEngine func(),
	onCancelAdd func(),
	onCancelAddBookmark func(),
	onSubmit func(),
	onExit func(),
) *InputPane {
	return &InputPane{
		query:               query,
		pageState:           pageState,
		searchEngine:        searchEngine,
		engines:             engines,
		adding:              adding,
		addingBookmark:      addingBookmark,
		onAddEngine:         onAddEngine,
		onCancelAdd:         onCancelAdd,
		onCancelAddBookmark: onCancelAddBookmark,
		onSubmit:            onSubmit,
		onExit:              onExit,
	}
}

// View 是搜索栏：左侧是返回箭头（显式搜索模式时）与页面图标，中间是
// 输入框，网页模式下输入框右侧还有搜索引擎选择器。输入框始终保持焦点，
// ↑/↓ 由 ContentPane 的窗口快捷键处理。
func (inputPane *InputPane) View() ui.Element {
	return ui.Row().
		Style(design.SearchBar).
		Children(func() {
			ui.Row().Style(design.SearchPrefix).Children(func() {
				ui.Show(inputPane.showsBack, func() {
					ui.Icon(icons.Back).
						Style(design.SearchIcon, style.Cursor(style.CursorPointer)).
						OnClick(func() {
							// 表单打开时，返回先取消添加，而不是切回主页后
							// 把表单留在原处。
							if inputPane.formOpen() {
								inputPane.cancelForm()
								return
							}
							// 回到主页根页面；如果输入框里还有查询，app 的页面
							// 状态联动会把它转成主页混合搜索结果。
							inputPane.pageState.Set(launcher.PageState{Kind: launcher.PageHome})
						})
				})
				ui.Icon(inputPane.modeIcon).Style(design.SearchIcon)
			})
			inputPane.input = ui.TextInput(inputPane.query).
				Placeholder(inputPane.placeholder).
				OnSubmit(func() {
					if inputPane.formOpen() {
						return
					}
					if inputPane.onSubmit != nil {
						inputPane.onSubmit()
					}
				})
			inputPane.input.Label(locales.Search)
			inputPane.input.Style(design.SearchInput, style.Dynamic(func() style.Attr {
				// 添加表单打开时搜索框只读，不再显示文本光标，避免看起来可编辑。
				if inputPane.formOpenGet() {
					return style.Cursor(style.CursorDefault)
				}
				return style.Attr{}
			}))
			// 添加表单打开时，搜索框只读，用户不能继续输入关键词。
			inputPane.input.ReadOnly(inputPane.formOpenGet)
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
		Disabled(func() bool { return inputPane.adding != nil && inputPane.adding.Get() }).
		Children(func() {
			// Dynamic 跟着 searchEngine、engines 和 adding 重建：切换引擎、
			// 站点图标异步到达或打开添加表单时，图标和名称一起更新。
			ui.Dynamic(func() {
				if inputPane.adding != nil && inputPane.adding.Get() {
					ui.Icon(icons.Plus).Style(design.SearchEngineIcon, style.TextColor(design.Accent))
					ui.Text(locales.AddSearchEngine()).Style(design.SearchEngineText)
					return
				}
				engine := launcher.FindSearchEngine(inputPane.engines.Get(), inputPane.searchEngine.Get())
				iconElement(engine.Icon, engine.IconColor, design.SearchEngineIcon)
				ui.Text(engine.Name).Style(design.SearchEngineText)
			})
			ui.Icon(icons.ChevronDown).Style(design.SearchEngineChevron)
		})
	// 选项在展开时才构建；Item 的值是引擎 Id，选中后写回 searchEngine。
	selectParts.Popup(func(panel ui.Element) {
		panel.Style(design.SearchEngineMenu)
		// 菜单在打开时构建一次；之后的自定义引擎变更会在下一次打开时生效。
		for _, engine := range inputPane.engines.Peek() {
			selectParts.Item(engine.Id).
				Label(engine.Name).
				Style(design.SearchEngineOption).
				Children(func() {
					iconElement(engine.Icon, engine.IconColor, design.SearchEngineOptionIcon)
					ui.Text(engine.Name)
				})
		}
		// 新增入口不参与单选值；点击后关闭菜单并交给 app 打开表单。
		ui.Box().Style(design.SearchEngineDivider)
		ui.Row().Style(design.SearchEngineOption).
			OnClick(func() {
				open.Set(false)
				if inputPane.onAddEngine != nil {
					inputPane.onAddEngine()
				}
			}).
			Children(func() {
				ui.Icon(icons.Plus).Style(design.SearchEngineOptionIcon, style.TextColor(design.Accent))
				ui.Text(locales.AddSearchEngine())
			})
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

// formOpenGet 是给绑定读取的表单状态：任一添加表单打开时返回 true。
func (inputPane *InputPane) formOpenGet() bool {
	engine := inputPane.adding != nil && inputPane.adding.Get()
	bookmark := inputPane.addingBookmark != nil && inputPane.addingBookmark.Get()
	return engine || bookmark
}

// formOpen 报告任一添加表单是否打开，供事件处理器使用。
func (inputPane *InputPane) formOpen() bool {
	engine := inputPane.adding != nil && inputPane.adding.Peek()
	bookmark := inputPane.addingBookmark != nil && inputPane.addingBookmark.Peek()
	return engine || bookmark
}

// cancelForm 关闭当前打开的添加表单。
func (inputPane *InputPane) cancelForm() {
	if inputPane.adding != nil && inputPane.adding.Peek() {
		if inputPane.onCancelAdd != nil {
			inputPane.onCancelAdd()
		}
		return
	}
	if inputPane.addingBookmark != nil && inputPane.addingBookmark.Peek() && inputPane.onCancelAddBookmark != nil {
		inputPane.onCancelAddBookmark()
	}
}

// isWebSearchMode 报告当前是否为网页搜索模式；只有该模式显示引擎选择器。
func (inputPane *InputPane) isWebSearchMode() bool {
	return inputPane.pageState.Get().Kind == launcher.PageWeb
}

// placeholder 返回输入框的占位文本：网页模式提示按 Enter 搜索，其余页面
// 使用普通的搜索提示。它是一个绑定，页面状态变化时随之更新。
func (inputPane *InputPane) placeholder() string {
	if inputPane.isWebSearchMode() {
		return locales.WebSearchPlaceholder()
	}
	return locales.Search()
}

// showsBack 报告当前是否为显式搜索模式；显式模式在页面图标左侧显示返回箭头。
func (inputPane *InputPane) showsBack() bool {
	return inputPane.pageState.Get().IsExplicitMode()
}

// modeIcon 返回当前页面对应的图标，未知页面回退到放大镜。
func (inputPane *InputPane) modeIcon() *ui.SVG {
	return launcher.ModeIcon(inputPane.pageState.Get().Kind)
}

// Focus 把键盘焦点交给搜索输入框；视图还没建立或元素已失效时什么也不做。
func (inputPane *InputPane) Focus() {
	if inputPane.input != nil && inputPane.input.Valid() {
		inputPane.input.Focus()
	}
}

// Clear 立即清空输入框的文本和查询信号。Escape 清空查询时直接改编辑器，
// 不依赖信号绑定下一帧才刷新。
func (inputPane *InputPane) Clear() {
	inputPane.query.Set("")
	if inputPane.input != nil && inputPane.input.Valid() {
		inputPane.input.ReplaceText(0, math.MaxInt, "")
	}
}

// escape 按当前页面状态决定 Escape 的行为：添加表单打开时先关闭表单；
// 有查询先清空（主页混合搜索清空后回到主页根页面，显式模式保留当前显式
// 页面）；查询为空时显式模式回到主页根页面，主页根页面退出启动器。
func (inputPane *InputPane) escape() {
	if inputPane.formOpen() {
		inputPane.cancelForm()
		return
	}
	if inputPane.query.Peek() != "" {
		inputPane.Clear()
		page := inputPane.pageState.Peek()
		if page.Kind == launcher.PageHomeSearch {
			inputPane.pageState.Set(launcher.PageState{Kind: launcher.PageHome})
		}
		return
	}
	if inputPane.pageState.Peek().Kind != launcher.PageHome {
		inputPane.pageState.Set(launcher.PageState{Kind: launcher.PageHome})
		return
	}
	if inputPane.onExit != nil {
		inputPane.onExit()
	}
}
