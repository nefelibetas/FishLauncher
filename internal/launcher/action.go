package launcher

import (
	"runtime"

	"fishlauncher/internal/design"
	"fishlauncher/internal/icons"
	"fishlauncher/locales"
)

// ActionItems 返回默认搜索模式、Query 为空时 ContentPane 展示的动作项：
// 除默认模式外的搜索模式、添加书签，以及 Windows 上的系统动作。默认模式
// 本身不列出。
//
// 名字取当前语言，语言切换后要重新调用。动作项没有大小和更新时间，
// Size 统一为 -1（未知），列表不显示右侧信息。
func ActionItems() []ContentItem {
	items := make([]ContentItem, 0, len(AllModes)+4)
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
	if runtime.GOOS == "windows" {
		items = append(items, windowsActions()...)
	}
	items = append(items,
		ContentItem{
			Id:        ActionAddBookmark,
			Icon:      icons.BookmarkPlus,
			IconColor: design.Success,
			Name:      locales.AddBookmark(),
			Size:      -1,
		},
	)
	return items
}

// windowsActions 返回 Windows 的系统动作。它们不是 InstalledApps 里的
// 应用，也不参与启动器搜索，只在默认模式、Query 为空的动作列表中出现。
func windowsActions() []ContentItem {
	return []ContentItem{
		{
			Id:        ActionControlPanel,
			Icon:      icons.ControlPanel,
			IconColor: design.Warning,
			Name:      locales.ControlPanel(),
			Size:      -1,
		},
		{
			Id:        ActionTaskManager,
			Icon:      icons.TaskManager,
			IconColor: design.Success,
			Name:      locales.TaskManager(),
			Size:      -1,
		},
		{
			Id:        ActionSettings,
			Icon:      icons.Settings,
			IconColor: design.Accent,
			Name:      locales.WindowsSettings(),
			Size:      -1,
		},
	}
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
