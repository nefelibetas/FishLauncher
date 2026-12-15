package launcher

import (
	"fishlauncher/internal/icons"

	"github.com/egoist/mygo/ui"
)

// SearchMode 是启动器支持的搜索模式。
type SearchMode string

// 搜索模式。ModeHome 是启动器打开时的根页面（动作列表）；ModeApps 是
// 应用搜索模式，进入后即使 Query 为空也展示全部应用。
const (
	ModeHome      SearchMode = "home"
	ModeApps      SearchMode = "app"
	ModeFiles     SearchMode = "files"
	ModeWeb       SearchMode = "web"
	ModeClipboard SearchMode = "clipboard"
)

// DefaultMode 是启动器打开时的根页面模式。
const DefaultMode = ModeHome

// AllModes 是动作列表里可进入的全部搜索模式，按展示顺序排列。
var AllModes = []SearchMode{
	ModeApps,
	ModeFiles,
	ModeWeb,
	ModeClipboard,
}

// ModeIcon 返回搜索模式对应的图标，未知模式回退到放大镜。
func ModeIcon(mode SearchMode) *ui.SVG {
	switch mode {
	case ModeHome:
		return icons.Search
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
