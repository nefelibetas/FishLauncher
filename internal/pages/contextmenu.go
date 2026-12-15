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
	// 右键唤出菜单时先把选中项移到这一行，菜单和选中高亮保持一致；
	// OnMenuPress 在菜单构建前触发，不会在菜单绑定里写信号。
	row.Element().OnMenuPress(func(ui.Point) {
		contentPane.selected.Set(item.Id)
	}).PopoverMenu(build)
}

// contextMenuBuilder 按条目来源选择菜单内容；预设动作项不提供右键菜单。
func (contentPane *ContentPane) contextMenuBuilder(item launcher.ContentItem) func(*ui.Menu) {
	switch {
	case strings.HasPrefix(string(item.Id), "app:"):
		return func(menu *ui.Menu) { contentPane.appContextMenu(menu, item) }
	case strings.HasPrefix(string(item.Id), "file:"):
		return func(menu *ui.Menu) { contentPane.fileContextMenu(menu, item) }
	case strings.HasPrefix(string(item.Id), "clipboard:"):
		return func(menu *ui.Menu) { contentPane.clipboardContextMenu(menu, item) }
	case strings.HasPrefix(string(item.Id), "bookmark:"):
		return func(menu *ui.Menu) { contentPane.bookmarkContextMenu(menu, item) }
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

// bookmarkContextMenu 是主页固定书签的右键菜单。书签只能在自己之间上下
// 移动；到达首尾时对应菜单项禁用，不会越过预设动作项的边界。
func (contentPane *ContentPane) bookmarkContextMenu(menu *ui.Menu, item launcher.ContentItem) {
	contentPane.styleContextMenu(menu)
	contentPane.addContextMenuItem(menu, locales.ContextMoveUp(), icons.ArrowUpMenu, design.Accent, launcher.ContextMoveUp, item).
		Disabled(contentPane.bookmarkMoveDisabled(item, -1))
	contentPane.addContextMenuItem(menu, locales.ContextMoveDown(), icons.ArrowDownMenu, design.Accent, launcher.ContextMoveDown, item).
		Disabled(contentPane.bookmarkMoveDisabled(item, 1))
	contentPane.addContextMenuItem(menu, locales.ContextDelete(), icons.TrashMenu, design.Danger, launcher.ContextDelete, item).Danger()
}

// bookmarkMoveDisabled 报告书签在指定方向上是否已经到达书签组边界。
// 动作列表里书签排在预设动作之前，因此最后一个书签之后就是预设动作。
func (contentPane *ContentPane) bookmarkMoveDisabled(item launcher.ContentItem, delta int) bool {
	index, first, last := -1, -1, -1
	for i, candidate := range contentPane.actions.Peek() {
		if !strings.HasPrefix(string(candidate.Id), "bookmark:") {
			continue
		}
		if first < 0 {
			first = i
		}
		last = i
		if candidate.Id == item.Id {
			index = i
		}
	}
	if index < 0 {
		return true
	}
	if delta < 0 {
		return index <= first
	}
	return index >= last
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
