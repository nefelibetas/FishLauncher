package launcher

import "github.com/egoist/mygo"

// 动作项的 ID；其余条目用下面的构造函数生成。
const (
	// ActionAddBookmark 是“添加书签”动作。
	ActionAddBookmark ItemId = "action:add-bookmark"
	// ActionBookmarks 是“书签”动作。
	ActionBookmarks ItemId = "action:bookmarks"

	// ActionControlPanel 打开 Windows 控制面板。
	ActionControlPanel ItemId = "action:control-panel"
	// ActionTaskManager 打开任务管理器。
	ActionTaskManager ItemId = "action:task-manager"
	// ActionSettings 打开 Windows 设置。
	ActionSettings ItemId = "action:settings"
)

// ActionModeId 返回切换到 mode 搜索模式的动作项 ID。
func ActionModeId(mode SearchMode) ItemId {
	return ItemId("action:mode:" + string(mode))
}

// AppId 返回应用的条目 ID。
func AppId(app mygo.InstalledApp) ItemId {
	return ItemId("app:" + app.ID)
}

// FileId 返回文件的条目 ID。
func FileId(path string) ItemId {
	return ItemId("file:" + path)
}

// BookmarkId 返回书签的条目 ID。
func BookmarkId(id string) ItemId {
	return ItemId("bookmark:" + id)
}

// ClipboardId 返回剪贴板历史条目的条目 ID。
func ClipboardId(id string) ItemId {
	return ItemId("clipboard:" + id)
}
