// Package components 保存启动器的原生界面组件。
package pages

import (
	"fishlauncher/internal/icons"
	"fishlauncher/internal/launcher"
	"fishlauncher/locales"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type InputPane struct {
	input      ui.Element
	query      *ui.Signal[string]
	searchMode *ui.Signal[launcher.SearchMode]
}

var (
	searchStyle = style.Of(
		style.Gap(8),
		style.Align(style.Center),
		style.Direction(style.Horizontal),
	)
	prefixStyle = style.Of(
		style.Gap(2),
		style.Align(style.Start),
		style.Direction(style.Horizontal),
	)
	glassStyle = style.Of(
		style.FontSize(16),
		style.TextColor(style.Palette.TextMuted),
	)
	inputStyle = style.Of(
		style.Grow(1),
		style.FontSize(16),
		style.Background(style.Transparent),
		style.BorderColor(style.Transparent),
		style.Focused(style.BorderColor(style.Transparent)),
		style.Hover(style.BorderColor(style.Transparent)),
	)
)

func NewInputPane(query *ui.Signal[string], searchMode *ui.Signal[launcher.SearchMode]) *InputPane {
	return &InputPane{
		query:      query,
		searchMode: searchMode,
	}
}

func (inputPane *InputPane) View() ui.Element {
	return ui.Row().
		Style(searchStyle).
		Children(func() {
			ui.Row().Style(prefixStyle).Children(func() {
				ui.Show(inputPane.offDefaultMode, func() {
					ui.Icon(icons.Back).Style(glassStyle).OnClick(func() {
						// todo: 退出到默认状态
					})
				})
				ui.Icon(inputPane.modeIcon).Style(glassStyle)
			})
			inputPane.input = ui.TextInput(inputPane.query).
				Placeholder(locales.Search).
				OnSubmit(func() {}).
				Label(locales.Search).
				Style(inputStyle)
		})
}

// offDefaultMode 报告当前搜索模式是否不是默认模式；不是时在模式图标左侧显示返回箭头。
func (inputPane *InputPane) offDefaultMode() bool {
	return inputPane.searchMode.Get() != launcher.DefaultMode
}

// modeIcon 返回当前搜索模式对应的图标，未知模式回退到放大镜。
func (inputPane *InputPane) modeIcon() *ui.SVG {
	switch inputPane.searchMode.Get() {
	case launcher.ModeApps:
		return icons.Apps
	case launcher.ModeFiles:
		return icons.Files
	case launcher.ModeWeb:
		return icons.Web
	case launcher.ModeClipboard:
		return icons.Clipboard
	default:
		return icons.Search
	}
}

func (inputpane *InputPane) Focus() {
	inputpane.input.Focus()
}
