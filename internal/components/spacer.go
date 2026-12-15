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
		style.Background(design.Divider),
	)
	verticalSpacerStyle = style.Of(
		style.Width(1),
		style.Height(style.Fill),
		style.NoShrink(true),
		style.Background(design.Divider),
	)
)

// HorizontalSpacer 是 1 DIP 高的水平分隔线，宽度填满父容器。
func HorizontalSpacer() ui.Element {
	return ui.Box().BaseStyle(horizontalSpacerStyle).Role(ui.RoleSeparator)
}

// VerticalSpacer 是 1 DIP 宽的垂直分隔线，高度填满父容器。
func VerticalSpacer() ui.Element {
	return ui.Box().BaseStyle(verticalSpacerStyle).Role(ui.RoleSeparator)
}
