package pages

import (
	"fishlauncher/internal/design"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// iconElement 显示一个图标源：SVG 用 Icon，按 color 上色；位图用 Image，
// 保留自身颜色。attrs 决定尺寸等外观。
func iconElement(src ui.ImageSource, color style.Color, attrs ...style.Attr) {
	switch icon := src.(type) {
	case *ui.SVG:
		attrs = append(attrs, style.TextColor(color))
		ui.Icon(icon).Style(attrs...)
	case *ui.Bitmap:
		ui.Image(icon).Style(attrs...)
	}
}

// contentIcon 显示列表行的静态图标。
func contentIcon(src ui.ImageSource, color style.Color) {
	iconElement(src, color, design.RowIcon)
}
