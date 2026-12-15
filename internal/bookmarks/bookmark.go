// Package bookmarks 保存书签目标以及它们的分类规则。
package bookmarks

// Bookmark 是一个已保存的目标：URL 或文件路径。Name 是 ContentPane
// 显示的名称，Address 是实际打开的目标。
type Bookmark struct {
	// ID 是书签的稳定标识，用于列表键和删除、更新时定位。
	ID string
	// Name 是用户在列表中看到的名称。
	Name string
	// Address 是要打开的 URL 或文件路径。
	Address string
	// IconKey 是应用图标缓存键；为空时主页使用通用书签图标。
	IconKey string
}
