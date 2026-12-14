package components

import (
	"fishlauncher/internal/design"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	horizontalSpacerStyle = style.Of(
		style.Width(style.Fill),
		style.Height(1),
		style.NoShrink(true),
		style.Background(design.Border),
	)
	verticalSpacerStyle = style.Of(
		style.Width(1),
		style.Height(style.Fill),
		style.NoShrink(true),
		style.Background(design.Border),
	)
)

func HorizontalSpacer() ui.Element {
	return ui.Box().BaseStyle(horizontalSpacerStyle).Role(ui.RoleSeparator)
}

func VerticalSpacer() ui.Element {
	return ui.Box().BaseStyle(verticalSpacerStyle).Role(ui.RoleSeparator)
}
