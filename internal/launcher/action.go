package launcher

import (
	"fishlauncher/internal/design"
	"fishlauncher/internal/icons"
	"fishlauncher/locales"
)

// ActionItems 返回默认搜索模式、Query 为空时 ContentPane 展示的动作项：
// 除默认模式外的搜索模式、添加书签和书签。默认模式本身不列出。
//
// 名字取当前语言，语言切换后要重新调用。
func ActionItems() []ContentItem {
	items := make([]ContentItem, 0, len(AllModes)+1)
	for _, mode := range AllModes {
		if mode == DefaultMode {
			continue
		}
		items = append(items, ContentItem{
			Id:        ActionModeId(mode),
			Icon:      ModeIcon(mode),
			IconColor: modeColor(mode),
			Name:      modeName(mode),
			Size:      -1,
		})
	}
	items = append(items,
		ContentItem{
			Id:        ActionAddBookmark,
			Icon:      icons.BookmarkPlus,
			IconColor: design.Success,
			Name:      locales.AddBookmark(),
			Size:      -1,
		},
		ContentItem{
			Id:        ActionBookmarks,
			Icon:      icons.Bookmark,
			IconColor: design.Warning,
			Name:      locales.Bookmarks(),
			Size:      -1,
		},
	)
	return items
}

// modeName 返回搜索模式在界面上的名字。
func modeName(mode SearchMode) string {
	switch mode {
	case ModeApps:
		return locales.ModeApps()
	case ModeFiles:
		return locales.ModeFiles()
	case ModeWeb:
		return locales.ModeWeb()
	case ModeClipboard:
		return locales.ModeClipboard()
	default:
		return string(mode)
	}
}
