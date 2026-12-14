package launcher

import "github.com/egoist/mygo"

// ItemId 的格式是 "来源:标识"：冒号前的来源说明条目是什么，冒号后的
// 部分由来源决定。动作项以 "action:" 开头，应用是 "app:"+应用 ID，
// 文件是 "file:"+路径，书签是 "bookmark:"+书签 ID。
const (
	// ActionAddBookmark 是“添加书签”动作。
	ActionAddBookmark ItemId = "action:add-bookmark"
	// ActionBookmarks 是“书签”动作。
	ActionBookmarks ItemId = "action:bookmarks"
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
