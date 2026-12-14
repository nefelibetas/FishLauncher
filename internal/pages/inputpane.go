// Package pages 保存启动器的原生界面页面。
package pages

import (
	"fishlauncher/internal/design"
	"fishlauncher/internal/icons"
	"fishlauncher/internal/launcher"
	"fishlauncher/locales"

	"github.com/egoist/mygo/ui"
)

type InputPane struct {
	input      ui.Element
	query      *ui.Signal[string]
	searchMode *ui.Signal[launcher.SearchMode]
}

func NewInputPane(query *ui.Signal[string], searchMode *ui.Signal[launcher.SearchMode]) *InputPane {
	return &InputPane{
		query:      query,
		searchMode: searchMode,
	}
}

// View 是搜索栏：左侧是返回箭头（非默认模式时）与模式图标，右侧是输入框。
// 输入框始终保持焦点，↑/↓ 由 ContentPane 的窗口快捷键处理。
func (inputPane *InputPane) View() ui.Element {
	return ui.Row().
		Style(design.SearchBar).
		Children(func() {
			ui.Row().Style(design.SearchPrefix).Children(func() {
				ui.Show(inputPane.offDefaultMode, func() {
					ui.Icon(icons.Back).Style(design.SearchIcon).OnClick(func() {
						// todo: 退出到默认状态
					})
				})
				ui.Icon(inputPane.modeIcon).Style(design.SearchIcon)
			})
			inputPane.input = ui.TextInput(inputPane.query).
				Placeholder(locales.Search).
				OnSubmit(func() {}).
				Label(locales.Search).
				Style(design.SearchInput)
		})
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
func (inputpane *InputPane) Focus() {
	inputpane.input.Focus()
}
