package app

import (
	"errors"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"fishlauncher/internal/icons"
	"fishlauncher/internal/launcher"
	"fishlauncher/internal/shell"
	"fishlauncher/locales"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
)

// bookmarksFile 返回主页书签的 JSON 文件位置。
func bookmarksFile() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "FishLauncher", "bookmarks.json")
}

// refreshActionItems 把内置动作项和固定在主页的书签合并后发布给内容区。
// 书签放在最前面，让固定项一眼可见。
func (l *FishLauncher) refreshActionItems() {
	items := buildActionItems()
	pinned := l.Bookmarks.All()
	if len(pinned) == 0 {
		l.Actions.Set(items)
		return
	}
	combined := make([]launcher.ContentItem, 0, len(pinned)+len(items))
	for _, bookmark := range pinned {
		entry := launcher.ContentItem{
			Id:   launcher.BookmarkId(bookmark.ID),
			Name: bookmark.Name,
			Size: -1,
		}
		iconKey := bookmark.IconKey
		if iconKey == "" && !isWebAddress(bookmark.Address) {
			// 旧版书签没有保存 IconKey，用解析后的路径同样能读取应用图标。
			iconKey = bookmark.Address
		}
		if iconKey != "" {
			// 固定的应用复用应用图标缓存，加载前用应用占位图标。
			entry.IconKey = iconKey
		} else {
			entry.Icon = icons.Bookmark
		}
		combined = append(combined, entry)
	}
	combined = append(combined, items...)
	l.Actions.Set(combined)
}

// openAddBookmark 在主页显示添加书签表单；打开前先清空查询并回到主页。
func (l *FishLauncher) openAddBookmark() {
	l.SearchMode.Set(launcher.DefaultMode)
	l.clearQuery()
	l.AddingBookmark.Set(true)
}

// cancelAddBookmark 关闭添加书签表单并把焦点还给搜索框。
func (l *FishLauncher) cancelAddBookmark() {
	l.AddingBookmark.Set(false)
	if l.inputPane != nil {
		l.inputPane.Focus()
	}
}

// addBookmark 校验并保存手动添加的书签，成功后刷新主页动作列表。
func (l *FishLauncher) addBookmark(name, address string) error {
	name = strings.TrimSpace(name)
	address = strings.TrimSpace(address)
	if name == "" {
		return errors.New(locales.BookmarkNameRequired())
	}
	if address == "" {
		return errors.New(locales.BookmarkAddressRequired())
	}
	if !validBookmarkAddress(address) {
		return errors.New(locales.BookmarkAddressInvalid())
	}
	for _, bookmark := range l.Bookmarks.All() {
		if strings.EqualFold(strings.TrimSpace(bookmark.Address), address) {
			return errors.New(locales.BookmarkDuplicate())
		}
	}
	if _, _, err := l.Bookmarks.Add(name, address, ""); err != nil {
		log.Print("add bookmark: ", err)
		return errors.New(locales.BookmarkSaveFailed())
	}
	l.refreshActionItems()
	l.AddingBookmark.Set(false)
	if l.inputPane != nil {
		l.inputPane.Focus()
	}
	return nil
}

// validBookmarkAddress 接受 http(s) 网址或本地路径。
func validBookmarkAddress(address string) bool {
	if isWebAddress(address) {
		parsed, err := url.Parse(address)
		return err == nil && parsed.Host != ""
	}
	return !strings.Contains(address, "://")
}

// pinApp 把应用固定到主页：地址使用解析后的真实路径，名称使用应用名，
// 并保存应用路径以便主页复用应用图标。
func (l *FishLauncher) pinApp(item launcher.ContentItem) {
	app, ok := l.Apps.App(item.Id)
	if !ok {
		return
	}
	address := shell.ResolvePath(app.Path)
	if address == "" {
		address = app.Path
	}
	if _, _, err := l.Bookmarks.Add(app.Name, address, app.Path); err != nil {
		log.Print("add bookmark: ", err)
		return
	}
	l.refreshActionItems()
}

// moveBookmark 在固定书签之间上下移动；书签整体排在预设动作之上，
// 因此不会移动到预设动作下面。
func (l *FishLauncher) moveBookmark(item launcher.ContentItem, delta int) {
	id := strings.TrimPrefix(string(item.Id), "bookmark:")
	moved, err := l.Bookmarks.Move(id, delta)
	if err != nil {
		log.Print("move bookmark: ", err)
		return
	}
	if moved {
		l.refreshActionItems()
	}
}

// deleteBookmark 删除主页固定书签并刷新动作列表。
func (l *FishLauncher) deleteBookmark(item launcher.ContentItem) {
	id := strings.TrimPrefix(string(item.Id), "bookmark:")
	removed, err := l.Bookmarks.Remove(id)
	if err != nil {
		log.Print("delete bookmark: ", err)
		return
	}
	if removed {
		l.refreshActionItems()
	}
}

// handleContextAction 执行搜索结果右键菜单中的操作，并按要求在每次操作后
// 回到默认模式、清空查询。
func (l *FishLauncher) handleContextAction(action launcher.ContextAction, item launcher.ContentItem) {
	switch action {
	case launcher.ContextRun, launcher.ContextCopy:
		l.activateItem(item)
	case launcher.ContextDelete:
		if strings.HasPrefix(string(item.Id), "bookmark:") {
			l.deleteBookmark(item)
		} else {
			l.deleteClipboardItem(item)
		}
	case launcher.ContextMoveUp:
		l.moveBookmark(item, -1)
	case launcher.ContextMoveDown:
		l.moveBookmark(item, 1)
	case launcher.ContextRunAsAdmin:
		l.runAsAdmin(item)
	case launcher.ContextCopyPath:
		l.copyItemPath(item)
	case launcher.ContextOpenLocation:
		l.openItemLocation(item)
	case launcher.ContextPinHome:
		l.pinApp(item)
		// 固定后回到主页但保持面板打开，方便继续操作。
		l.returnToRoot()
	case launcher.ContextOpenWith:
		path := l.itemPath(item)
		if path == "" {
			return
		}
		l.resetToRoot()
		if err := shell.OpenWith(path); err != nil {
			log.Print("open with: ", err)
		}
	case launcher.ContextProperties:
		path := l.itemPath(item)
		if path == "" {
			return
		}
		l.resetToRoot()
		if err := shell.ShowProperties(path); err != nil {
			log.Print("show properties: ", err)
		}
	}
}

// itemPath 返回条目的文件系统路径；应用快捷方式解析到目标路径。
func (l *FishLauncher) itemPath(item launcher.ContentItem) string {
	if strings.HasPrefix(string(item.Id), "app:") {
		if app, ok := l.Apps.App(item.Id); ok {
			if path := shell.ResolvePath(app.Path); path != "" {
				return path
			}
			return app.Path
		}
	}
	if item.Path != "" {
		return item.Path
	}
	return strings.TrimPrefix(string(item.Id), "file:")
}

func (l *FishLauncher) runAsAdmin(item launcher.ContentItem) {
	path := l.itemPath(item)
	if path == "" {
		return
	}
	// 应用使用 Start 菜单入口，保留快捷方式参数；普通文件直接使用路径。
	if app, ok := l.Apps.App(item.Id); ok {
		path = app.Path
	}
	l.resetToRoot()
	if err := shell.RunAsAdmin(path); err != nil {
		log.Print("run as administrator: ", err)
	}
}

func (l *FishLauncher) copyItemPath(item launcher.ContentItem) {
	path := l.itemPath(item)
	if path == "" {
		return
	}
	l.resetToRoot()
	if err := writeClipboardText(path); err != nil {
		log.Print("copy path: ", err)
	}
}

func (l *FishLauncher) openItemLocation(item launcher.ContentItem) {
	path := l.itemPath(item)
	l.resetToRoot()
	if path == "" || strings.HasPrefix(strings.ToLower(path), "shell:") {
		return
	}
	parent := filepath.Dir(filepath.Clean(path))
	if parent == "" || parent == path {
		return
	}
	if err := mygo.Shell.OpenPath(parent); err != nil {
		log.Print("open location: ", err)
	}
}

func (l *FishLauncher) deleteClipboardItem(item launcher.ContentItem) {
	id := strings.TrimPrefix(string(item.Id), "clipboard:")
	if l.Clipboard.Delete(id) {
		l.ClipboardEntries.Set(l.Clipboard.Entries())
	}
}

// writeClipboardText 把一段纯文本写入系统剪贴板。
func writeClipboardText(text string) error {
	data := transfer.New(transfer.NewItem(transfer.Bytes(transfer.Text, []byte(text))))
	return mygo.Clipboard.Write(data)
}

func isWebAddress(address string) bool {
	lower := strings.ToLower(strings.TrimSpace(address))
	return strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://")
}
