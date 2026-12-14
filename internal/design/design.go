// Package design 是 FishLauncher 的设计系统。
//
// 界面代码从这里取文本样式、颜色、间距、尺寸和圆角，不再直接写裸数字或
// style.Palette。颜色是 MyGo 主题调色板的别名，自动跟随明暗主题；间距基于
// 4 DIP 网格。需要新的值或新的样式时，先加在这里，再在界面里使用。
package design

import "github.com/egoist/mygo/style"

// 间距：4 DIP 网格。
const (
	SpaceXS = 4
	SpaceSM = 8
	SpaceMD = 12
	SpaceLG = 16
	SpaceXL = 24
)

// 字体大小。
const (
	FontCaption = 12 // 路径、元信息、分组标题
	FontBody    = 14 // 正文
	FontTitle   = 16 // 条目标题、搜索框
	FontDisplay = 18 // 搜索图标等强调元素
)

// 尺寸。
const (
	IconRow         = 22 // 列表行图标
	RowMinHeight    = 44 // 列表行最小高度
	SearchMinHeight = 48 // 搜索栏高度
)

// 圆角。
const (
	RadiusSmall  = 6
	RadiusMedium = 8
)

// 颜色：主题调色板的语义别名。
var (
	Text      = style.Palette.Text
	TextMuted = style.Palette.TextMuted

	Background     = style.Palette.Background
	Surface        = style.Palette.Surface
	SurfaceHover   = style.Palette.SurfaceHover
	SurfacePressed = style.Palette.SurfacePressed
	Border         = style.Palette.Border

	Accent  = style.Palette.Accent
	Success = style.Palette.Success
	Warning = style.Palette.Warning
	Danger  = style.Palette.Danger
)

// 品牌色是固定值，不随主题变化。
var (
	BrandBing       = style.Hex("#258FFB")
	BrandBaidu      = style.Hex("#2932E1")
	BrandGoogle     = style.Hex("#4285F4")
	BrandDuckDuckGo = style.Hex("#DE5833")
)
