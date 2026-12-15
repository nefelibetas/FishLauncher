package pages

import (
	"strings"

	"fishlauncher/internal/design"
	"fishlauncher/internal/icons"
	"fishlauncher/internal/launcher"
	"fishlauncher/locales"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// attachContextMenu 为搜索结果行绑定右键菜单。菜单使用窗口内绘制样式，
// 以便统一显示图标、文字和设计系统配色。
func (contentPane *ContentPane) attachContextMenu(item launcher.ContentItem, row ui.ListRow) {
	build := contentPane.contextMenuBuilder(item)
	if build == nil {
		return
	}
	row.Element().PopoverMenu(build)
}

// contextMenuBuilder 按条目来源选择菜单内容；动作项和书签不提供右键菜单。
func (contentPane *ContentPane) contextMenuBuilder(item launcher.ContentItem) func(*ui.Menu) {
	switch {
	case strings.HasPrefix(string(item.Id), "app:"):
		return func(menu *ui.Menu) { contentPane.appContextMenu(menu, item) }
	case strings.HasPrefix(string(item.Id), "file:"):
		return func(menu *ui.Menu) { contentPane.fileContextMenu(menu, item) }
	case strings.HasPrefix(string(item.Id), "clipboard:"):
		return func(menu *ui.Menu) { contentPane.clipboardContextMenu(menu, item) }
	default:
		return nil
	}
}

func (contentPane *ContentPane) styleContextMenu(menu *ui.Menu) {
	menu.Style(design.ContextMenu).
		ItemStyle(design.ContextMenuItem).
		SeparatorStyle(design.ContextMenuSeparator)
}

// addContextMenuItem 添加一个图标+文本的菜单项，点击后交给 app 执行。
func (contentPane *ContentPane) addContextMenuItem(
	menu *ui.Menu,
	label string,
	icon *mygo.MenuIcon,
	color style.Color,
	action launcher.ContextAction,
	item launcher.ContentItem,
) *ui.MenuItem {
	return menu.Item(label).
		ID(string(action)).
		Icon(icon).
		IconColor(color).
		OnClick(func() {
			if contentPane.contextAction != nil {
				contentPane.contextAction(action, item)
			}
		})
}

// appContextMenu 是应用搜索结果的右键菜单。
func (contentPane *ContentPane) appContextMenu(menu *ui.Menu, item launcher.ContentItem) {
	contentPane.styleContextMenu(menu)
	contentPane.addContextMenuItem(menu, locales.ContextRun(), icons.PlayMenu, design.Success, launcher.ContextRun, item)
	contentPane.addContextMenuItem(menu, locales.ContextRunAsAdmin(), icons.ShieldMenu, design.Warning, launcher.ContextRunAsAdmin, item)
	contentPane.addContextMenuItem(menu, locales.ContextCopyPath(), icons.CopyMenu, design.Accent, launcher.ContextCopyPath, item)
	contentPane.addContextMenuItem(menu, locales.ContextOpenLocation(), icons.FolderOpenMenu, design.Warning, launcher.ContextOpenLocation, item)
	contentPane.addContextMenuItem(menu, locales.ContextPinHome(), icons.PinMenu, design.Accent, launcher.ContextPinHome, item)
}

// clipboardContextMenu 是剪贴板历史结果的右键菜单。
func (contentPane *ContentPane) clipboardContextMenu(menu *ui.Menu, item launcher.ContentItem) {
	contentPane.styleContextMenu(menu)
	contentPane.addContextMenuItem(menu, locales.ContextCopy(), icons.CopyMenu, design.Accent, launcher.ContextCopy, item)
	deleteItem := contentPane.addContextMenuItem(menu, locales.ContextDelete(), icons.TrashMenu, design.Danger, launcher.ContextDelete, item).Danger()
	// 剪贴板删除先弹确认框，不直接执行，也不关闭面板。
	deleteItem.OnClick(func() {
		contentPane.pendingDelete = item
		if contentPane.deleteOpen != nil {
			contentPane.deleteOpen.Set(true)
		}
	})
}

// deleteConfirmDialog 是剪贴板条目的删除确认模态框。
func (contentPane *ContentPane) deleteConfirmDialog() {
	if contentPane.deleteOpen == nil {
		return
	}
	ui.AlertDialog(
		contentPane.deleteOpen,
		locales.ClipboardDeleteTitle(),
		locales.ClipboardDeleteMessage(),
		ui.AlertButton{Label: locales.Cancel()},
		ui.AlertButton{
			Label:       locales.ContextDelete(),
			Destructive: true,
			OnClick: func() {
				if contentPane.contextAction != nil {
					contentPane.contextAction(launcher.ContextDelete, contentPane.pendingDelete)
				}
			},
		},
	)
}

// fileContextMenu 是文件搜索结果的右键菜单。
func (contentPane *ContentPane) fileContextMenu(menu *ui.Menu, item launcher.ContentItem) {
	contentPane.styleContextMenu(menu)
	contentPane.addContextMenuItem(menu, locales.Open(), icons.PlayMenu, design.Success, launcher.ContextRun, item)
	contentPane.addContextMenuItem(menu, locales.ContextOpenWith(), icons.AppWindowMenu, design.Accent, launcher.ContextOpenWith, item)
	contentPane.addContextMenuItem(menu, locales.ContextOpenInFolder(), icons.FolderOpenMenu, design.Warning, launcher.ContextOpenLocation, item)
	contentPane.addContextMenuItem(menu, locales.ContextCopyPath(), icons.CopyMenu, design.Accent, launcher.ContextCopyPath, item)
	contentPane.addContextMenuItem(menu, locales.ContextProperties(), icons.InfoMenu, design.TextMuted, launcher.ContextProperties, item)
}
