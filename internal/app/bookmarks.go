package app

import (
	"log"
	"os"
	"path/filepath"
	"strings"

	"fishlauncher/internal/design"
	"fishlauncher/internal/icons"
	"fishlauncher/internal/launcher"
	"fishlauncher/internal/shell"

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
		combined = append(combined, launcher.ContentItem{
			Id:        launcher.BookmarkId(bookmark.ID),
			Icon:      icons.Bookmark,
			IconColor: design.Accent,
			Name:      bookmark.Name,
			Size:      -1,
		})
	}
	combined = append(combined, items...)
	l.Actions.Set(combined)
}

// pinApp 把应用固定到主页：地址使用解析后的真实路径，名称使用应用名。
func (l *FishLauncher) pinApp(item launcher.ContentItem) {
	app, ok := l.Apps.App(item.Id)
	if !ok {
		return
	}
	address := shell.ResolvePath(app.Path)
	if address == "" {
		address = app.Path
	}
	if _, _, err := l.Bookmarks.Add(app.Name, address); err != nil {
		log.Print("add bookmark: ", err)
		return
	}
	l.refreshActionItems()
}

// handleContextAction 执行搜索结果右键菜单中的操作，并按要求在每次操作后
// 回到默认模式、清空查询。
func (l *FishLauncher) handleContextAction(action launcher.ContextAction, item launcher.ContentItem) {
	switch action {
	case launcher.ContextRun, launcher.ContextCopy:
		l.activateItem(item)
	case launcher.ContextDelete:
		l.deleteClipboardItem(item)
	case launcher.ContextRunAsAdmin:
		l.runAsAdmin(item)
	case launcher.ContextCopyPath:
		l.copyItemPath(item)
	case launcher.ContextOpenLocation:
		l.openItemLocation(item)
	case launcher.ContextPinHome:
		l.pinApp(item)
		l.resetToRoot()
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
	l.resetToRoot()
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
