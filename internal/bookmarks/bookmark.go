// Package bookmarks 保存书签目标以及它们的分类规则。
package bookmarks

// Bookmark 是一个已保存的目标：URL 或文件路径。Name 是 ContentPane
// 显示的名称，Address 是实际打开的目标。
type Bookmark struct {
	ID      string
	Name    string
	Address string
}
