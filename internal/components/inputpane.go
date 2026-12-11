// Package components holds the native UI pieces of the launcher.
package components

import (
	"fishlauncher/locales"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type InputPane struct {
	input         ui.Element
	query         *ui.Signal[string]
	OnQueryChange func(value string)
}

var (
	searchIcon  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/></svg>`))
	searchStyle = style.Of(
		style.Gap(8),
		style.Align(style.Center),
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

func NewInputPane() *InputPane {
	return &InputPane{
		query: ui.NewSignal(""),
	}
}

func (inputPane *InputPane) View() ui.Element {
	return ui.Row().
		Style(searchStyle).
		Children(func() {
			ui.Icon(searchIcon).Style(glassStyle)
			inputPane.input = ui.TextInput(inputPane.query).
				Placeholder(locales.Search).
				OnSubmit(func() {}).
				Label(locales.Search).
				Style(inputStyle)
		})
}
