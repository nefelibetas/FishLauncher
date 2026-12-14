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
	// Back 是返回默认搜索模式的箭头，位于模式图标左侧。
	Back = must("arrow-left")
	// Bookmark 表示已保存的书签。
	Bookmark = must("bookmark")
	// BookmarkPlus 表示添加书签。
	BookmarkPlus = must("bookmark-plus")
)

// must 读取并解析嵌入的图标；图标文件缺失或无法解析属于编程错误，直接 panic。
func must(name string) *ui.SVG {
	data, err := files.ReadFile("svg/" + name + ".svg")
	if err != nil {
		panic(fmt.Errorf("icons: %w", err))
	}
	return ui.MustParseSVG(data)
}
