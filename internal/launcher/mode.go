package launcher

import (
	"fishlauncher/internal/design"
	"fishlauncher/internal/icons"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SearchMode 是启动器支持的搜索模式。
type SearchMode string

// 搜索模式；ModeApps 是默认的应用搜索，其余模式由动作项切换进入。
const (
	ModeApps      SearchMode = "app"
	ModeFiles     SearchMode = "files"
	ModeWeb       SearchMode = "web"
	ModeClipboard SearchMode = "clipboard"
)

// DefaultMode 是启动器打开时的搜索模式，也是输入框的默认图标所对应的模式。
const DefaultMode = ModeApps

// AllModes 是启动器支持的全部搜索模式，按展示顺序排列。
var AllModes = []SearchMode{
	ModeApps,
	ModeFiles,
	ModeWeb,
	ModeClipboard,
}

// ModeIcon 返回搜索模式对应的图标，未知模式回退到放大镜。
func ModeIcon(mode SearchMode) *ui.SVG {
	switch mode {
	case ModeApps:
		return icons.Apps
	case ModeFiles:
		return icons.Files
	case ModeWeb:
		return icons.Web
	case ModeClipboard:
		return icons.Clipboard
	default:
		return icons.Search
	}
}

// modeColor 返回搜索模式图标的颜色，只用于 SVG 图标；位图图标保留自身颜色。
func modeColor(mode SearchMode) style.Color {
	switch mode {
	case ModeFiles:
		return design.Warning
	case ModeWeb:
		return design.Success
	case ModeClipboard:
		return design.Accent
	default:
		return design.Accent
	}
}
