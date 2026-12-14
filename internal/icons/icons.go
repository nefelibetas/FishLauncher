// Package icons 提供启动器界面使用的图标。
//
// 图标取自 Lucide（ISC 许可证，见 LICENSE），以 SVG 随二进制嵌入，
// 在包初始化时解析一次，之后在所有窗口和视图中共享。
package icons

import (
	"embed"
	"fmt"

	"github.com/egoist/mygo/ui"
)

//go:embed svg/*.svg
var files embed.FS

var (
	// Search 是未知搜索模式的回退图标。
	Search = must("search")
	// Apps 表示搜索应用模式。
	Apps = must("layout-grid")
	// Files 表示搜索文件模式。
	Files = must("file")
	// Web 表示搜索网页模式。
	Web = must("globe")
	// Clipboard 表示剪贴板模式。
	Clipboard = must("clipboard")
	// Image 表示图片内容。
	Image = must("image")
	// Back 是返回默认搜索模式的箭头，位于模式图标左侧。
	Back = must("arrow-left")
	// ChevronDown 表示展开更多选项。
	ChevronDown = must("chevron-down")
	// 品牌图标：Bing、Baidu、Google 来自 Tabler Icons，
	// DuckDuckGo 来自 Simple Icons，商标归各自所有者。

	// Bing 是必应图标。
	Bing = must("brand-bing")
	// Baidu 是百度图标。
	Baidu = must("brand-baidu")
	// Google 是 Google 图标。
	Google = must("brand-google")
	// DuckDuckGo 是 DuckDuckGo 图标。
	DuckDuckGo = must("brand-duckduckgo")
	// Bookmark 表示已保存的书签。
	Bookmark = must("bookmark")
	// BookmarkPlus 表示添加书签。
	BookmarkPlus = must("bookmark-plus")
	// ControlPanel 表示控制面板。
	ControlPanel = must("sliders-horizontal")
	// TaskManager 表示任务管理器。
	TaskManager = must("activity")
	// Settings 表示系统设置。
	Settings = must("settings")
	// Plus 表示新增。
	Plus = must("plus")
)

// must 读取并解析嵌入的图标；图标文件缺失或无法解析属于编程错误，直接 panic。
func must(name string) *ui.SVG {
	data, err := files.ReadFile("svg/" + name + ".svg")
	if err != nil {
		panic(fmt.Errorf("icons: %w", err))
	}
	return ui.MustParseSVG(data)
}
