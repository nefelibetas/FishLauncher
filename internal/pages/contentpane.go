package pages

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"fishlauncher/internal/clipboard"
	"fishlauncher/internal/design"
	"fishlauncher/internal/files"
	"fishlauncher/internal/icons"
	"fishlauncher/internal/launcher"
	"fishlauncher/locales"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ContentPane 展示启动器的主内容区。
//
// 它只通过信号与外部通信：query 和 searchMode 决定展示动作项还是搜索结果，
// actions、results 是两种列表的数据，selected 与 app 共享当前选中项。
type ContentPane struct {
	query        *ui.Signal[string]
	searchMode   *ui.Signal[launcher.SearchMode]
	searchEngine *ui.Signal[string]
	engines      *ui.Signal[[]launcher.SearchEngine]
	actions      *ui.Signal[[]launcher.ContentItem]
	results      *ui.Signal[[]launcher.ContentItem]
	selected     *ui.Signal[launcher.ItemId]
	loading      *ui.Signal[bool]
	// filesLoading 和 filesError 描述文件索引状态，只影响文件模式的空态。
	filesLoading     *ui.Signal[bool]
	filesError       *ui.Signal[string]
	filesHasMore     *ui.Signal[bool]
	loadMore         func()
	adding           *ui.Signal[bool]
	addEngine        *AddEngineForm
	addingBookmark   *ui.Signal[bool]
	addBookmark      *AddBookmarkForm
	clipboardEntries *ui.Signal[[]clipboard.Entry]
	preview          *clipboardPreview
	// deleteOpen 控制删除剪贴板条目的确认对话框；pendingDelete 保存待删除项。
	deleteOpen    *ui.Signal[bool]
	pendingDelete launcher.ContentItem
	// activate 在点击行或按 Enter 时调用；app 在这里启动应用。
	activate func(launcher.ContentItem)
	// contextAction 在右键菜单项被选择时调用，由 app 执行对应操作。
	contextAction func(launcher.ContextAction, launcher.ContentItem)
	// icon 在行第一次出现时创建并返回该键的图标信号，同时开始加载。
	icon func(string) *ui.Signal[ui.ImageSource]
	// refocus 在鼠标点选剪贴板历史行后把焦点交还搜索框。
	refocus func()
	// list 是当前列表，用来把选中项滚动到可见位置。
	list *ui.ListElement[launcher.ContentItem, launcher.ItemId]
	// loadingMore 防止同一个结果列表重复请求下一页。
	loadingMore bool
}

// NewContentPane 连接 app 创建并持有的信号：query、searchMode、searchEngine、
// engines、actions、results、loading、filesLoading、filesError、adding 和
// addingBookmark 由 app 写，selected 由键盘导航写入；activate、contextAction
// 和 icon 由 app 提供，addEngine、addBookmark 分别是添加引擎和书签表单。
func NewContentPane(
	query *ui.Signal[string],
	searchMode *ui.Signal[launcher.SearchMode],
	searchEngine *ui.Signal[string],
	engines *ui.Signal[[]launcher.SearchEngine],
	actions *ui.Signal[[]launcher.ContentItem],
	results *ui.Signal[[]launcher.ContentItem],
	selected *ui.Signal[launcher.ItemId],
	loading *ui.Signal[bool],
	filesLoading *ui.Signal[bool],
	filesError *ui.Signal[string],
	filesHasMore *ui.Signal[bool],
	loadMore func(),
	adding *ui.Signal[bool],
	addEngine *AddEngineForm,
	addingBookmark *ui.Signal[bool],
	addBookmark *AddBookmarkForm,
	clipboardEntries *ui.Signal[[]clipboard.Entry],
	activate func(launcher.ContentItem),
	contextAction func(launcher.ContextAction, launcher.ContentItem),
	icon func(string) *ui.Signal[ui.ImageSource],
	refocus func(),
) *ContentPane {
	return &ContentPane{
		query:            query,
		searchMode:       searchMode,
		searchEngine:     searchEngine,
		engines:          engines,
		actions:          actions,
		results:          results,
		selected:         selected,
		loading:          loading,
		filesLoading:     filesLoading,
		filesError:       filesError,
		filesHasMore:     filesHasMore,
		loadMore:         loadMore,
		adding:           adding,
		addEngine:        addEngine,
		addingBookmark:   addingBookmark,
		addBookmark:      addBookmark,
		clipboardEntries: clipboardEntries,
		preview:          newClipboardPreview(clipboardEntries, selected),
		deleteOpen:       ui.NewSignal(false),
		activate:         activate,
		contextAction:    contextAction,
		icon:             icon,
		refocus:          refocus,
	}
}

// View 建立虚拟化列表、键盘导航和选中项。
//
// ↑/↓ 注册为窗口快捷键：单行输入框不消费这两个键，所以焦点留在搜索框时也
// 能移动选中项。←/→ 不注册，交给 TextInput 原生的光标移动。
func (contentPane *ContentPane) View() ui.Element {
	ui.Shortcut(0, ui.KeyDown, func() { contentPane.moveSelection(1) })
	ui.Shortcut(0, ui.KeyUp, func() { contentPane.moveSelection(-1) })
	// 文件结果行带路径，比其他列表行高；切换模式时同步固定行高，避免
	// 虚拟列表在滚动时因行高估算变化重新测量而跳动或重复挂载行。
	ui.Watch(
		func() launcher.SearchMode { return contentPane.searchMode.Get() },
		func(_, _ launcher.SearchMode) {
			if contentPane.list != nil && contentPane.list.Valid() {
				contentPane.list.RowHeight(contentPane.dataRowHeight(contentPane.searchMode.Peek()))
			}
		},
	)
	// 查询、模式或结果页变化后解除加载锁，允许下一次接近底部时继续加载。
	type pageState struct {
		query string
		mode  launcher.SearchMode
		count int
	}
	ui.Watch(
		func() pageState {
			return pageState{
				query: contentPane.query.Get(),
				mode:  contentPane.searchMode.Get(),
				count: len(contentPane.results.Get()),
			}
		},
		func(_, _ pageState) { contentPane.loadingMore = false },
	)
	// 列表变化后选中项可能已经不存在：落到第一项，空列表则清空，保证
	// selected 始终指向当前可见的条目。
	ui.Watch(
		func() launcher.ItemId {
			items := contentPane.visibleItems()
			if len(items) == 0 {
				return ""
			}
			current := contentPane.selected.Get()
			for _, item := range items {
				if item.Id == current {
					return current
				}
			}
			return items[0].Id
		},
		func(want, _ launcher.ItemId) {
			contentPane.selected.Set(want)
		},
	)
	// 每次打开表单都重置输入；Show 分支随后构建表单并自动聚焦名称。
	ui.Watch(
		func() bool { return contentPane.addingShown() },
		func(on, _ bool) {
			if on && contentPane.addEngine != nil {
				contentPane.addEngine.Reset()
			}
		},
	)
	ui.Watch(
		func() bool { return contentPane.bookmarkFormShown() },
		func(on, _ bool) {
			if on && contentPane.addBookmark != nil {
				contentPane.addBookmark.Reset()
			}
		},
	)
	contentPane.deleteConfirmDialog()
	return ui.Column().Style(design.Content).Children(func() {
		ui.Show(contentPane.isClipboardMode, func() {
			contentPane.clipboardView()
		}, func() {
			ui.Show(contentPane.addingShown, func() {
				contentPane.addEngine.View()
			})
			ui.Show(func() bool { return !contentPane.addingShown() && contentPane.bookmarkFormShown() }, func() {
				contentPane.addBookmark.View()
			})
			ui.Show(func() bool { return !contentPane.addingShown() && !contentPane.bookmarkFormShown() }, func() {
				// 有结果时只构建列表；空态用一个居中的图标加文本填满内容区。
				ui.Show(contentPane.emptyStateShown, func() {
					contentPane.emptyStateView()
				}, func() {
					contentPane.list = contentPane.newList(contentPane.rowContent)
					contentPane.watchScrollSelected()
					contentPane.watchLoadMore()
				})
			})
		})
	})
}

// emptyStateView 建立居中的空态：图标在上，提示文本在下。
func (contentPane *ContentPane) emptyStateView() {
	ui.Column().Style(design.EmptyState).Children(func() {
		// 空态保持挂载时，加载中、无结果与网页提示之间要跟着信号切换。
		ui.Dynamic(func() {
			src, color := contentPane.emptyIcon()
			iconElement(src, color, design.EmptyStateIcon)
		})
		ui.Text(func() string { return contentPane.emptyText() }).Style(design.EmptyStateText)
	})
}

// newList 建立通用的虚拟化结果列表。
func (contentPane *ContentPane) newList(row func(launcher.ContentItem, ui.ListRow)) *ui.ListElement[launcher.ContentItem, launcher.ItemId] {
	contentPane.list = ui.List(
		contentPane.visibleItems,
		func(item launcher.ContentItem) launcher.ItemId { return item.Id },
		row,
	).
		Select(contentPane.selected).
		OnActivate(contentPane.activateItem).
		RowLabel(func(item launcher.ContentItem) string { return item.Name }).
		// SelectionColor 会重建行的样式，必须先于 RowStyle：否则
		// 它会把 design.Row 丢掉，行方向等布局属性一起丢失。
		SelectionColor(design.RowSelected).
		RowStyle(design.Row).
		RowHeight(contentPane.dataRowHeight(contentPane.searchMode.Peek())).
		Style(style.Grow(1), style.Gap(design.SpaceXS))
	// 内容超出时一直显示滚动条，方便看出当前浏览位置。
	contentPane.list.KeepScrollbars(true)
	return contentPane.list
}

// dataRowHeight 返回当前列表使用的固定行高。应用、动作和剪贴板行只有
// 一行文本；文件结果额外显示路径，需要更高的固定行高。
func (contentPane *ContentPane) dataRowHeight(mode launcher.SearchMode) float32 {
	if mode == launcher.ModeFiles {
		return design.RowFileHeight
	}
	return design.RowMinHeight
}

// watchLoadMore 在虚拟列表滚到末尾且还有更多文件结果时加载下一页。
func (contentPane *ContentPane) watchLoadMore() {
	if contentPane.list == nil || contentPane.loadMore == nil || contentPane.filesHasMore == nil {
		return
	}
	ui.Watch(
		func() bool {
			if contentPane.list == nil || !contentPane.filesHasMore.Get() {
				return false
			}
			return contentPane.list.AtEnd()
		},
		func(atEnd, _ bool) {
			if atEnd {
				contentPane.requestLoadMore()
			}
		},
	)
}

// requestLoadMore 在当前列表仍允许加载下一页时请求一次，避免滚动和
// 行挂载同时触发多页。
func (contentPane *ContentPane) requestLoadMore() {
	if contentPane.loadingMore || contentPane.loadMore == nil || contentPane.filesHasMore == nil {
		return
	}
	if !contentPane.filesHasMore.Peek() {
		return
	}
	contentPane.loadingMore = true
	contentPane.loadMore()
}

// watchScrollSelected 在选中项变化时把它滚进视野；默认只在看不见时滚动，
// 可见的行不动。
func (contentPane *ContentPane) watchScrollSelected() {
	ui.Watch(
		func() int {
			return slices.IndexFunc(contentPane.visibleItems(), func(item launcher.ContentItem) bool {
				return item.Id == contentPane.selected.Get()
			})
		},
		func(index, _ int) {
			if index >= 0 && contentPane.list != nil {
				contentPane.list.ScrollTo(index, 0, design.MotionScroll)
			}
		},
	)
}

// addingShown 报告是否展示添加搜索引擎表单。
func (contentPane *ContentPane) addingShown() bool {
	return contentPane.adding != nil && contentPane.adding.Get() && contentPane.addEngine != nil
}

// bookmarkFormShown 报告是否展示添加书签表单。
func (contentPane *ContentPane) bookmarkFormShown() bool {
	return contentPane.addingBookmark != nil && contentPane.addingBookmark.Get() && contentPane.addBookmark != nil
}

// actionsShown 报告是否展示动作项：根页面（DefaultMode）且 Query 为空。
func (contentPane *ContentPane) actionsShown() bool {
	return contentPane.query.Get() == "" && contentPane.searchMode.Get() == launcher.DefaultMode
}

// visibleItems 返回当前展示的条目：根页面 Query 为空时显示动作项；
// 应用搜索和剪贴板模式始终显示结果（应用搜索 Query 为空时为全部应用）；
// 其余模式 Query 为空时返回 nil（空态）。
func (contentPane *ContentPane) visibleItems() []launcher.ContentItem {
	mode := contentPane.searchMode.Get()
	if mode == launcher.ModeClipboard || mode == launcher.ModeApps {
		return contentPane.results.Get()
	}
	if mode == launcher.DefaultMode {
		if contentPane.query.Get() == "" {
			return contentPane.actions.Get()
		}
		return contentPane.results.Get()
	}
	if contentPane.query.Get() != "" {
		return contentPane.results.Get()
	}
	return nil
}

// isClipboardMode 报告当前是否为剪贴板历史模式；该模式使用左右分栏布局。
func (contentPane *ContentPane) isClipboardMode() bool {
	return contentPane.searchMode.Get() == launcher.ModeClipboard
}

// loadingApps 报告是否正在加载应用结果：应用搜索模式，或根页面已有查询
// 时显示；动作项本身不依赖应用列表。
func (contentPane *ContentPane) loadingApps() bool {
	if !contentPane.loading.Get() || len(contentPane.results.Get()) != 0 {
		return false
	}
	mode := contentPane.searchMode.Get()
	return mode == launcher.ModeApps ||
		(mode == launcher.DefaultMode && contentPane.query.Get() != "")
}

// loadingFiles 报告文件索引是否仍在构建，此时文件模式显示索引提示。
func (contentPane *ContentPane) loadingFiles() bool {
	return contentPane.searchMode.Get() == launcher.ModeFiles &&
		contentPane.filesLoading != nil &&
		contentPane.filesLoading.Get() &&
		len(contentPane.results.Get()) == 0
}

// fileError 返回文件索引的错误码；非文件模式或没有错误时为空。
func (contentPane *ContentPane) fileError() string {
	if contentPane.searchMode.Get() != launcher.ModeFiles || contentPane.filesError == nil {
		return ""
	}
	return contentPane.filesError.Get()
}

// webTyping 报告网页模式正在输入关键词。此时按 Enter 直接搜索，内容区
// 显示按 Enter 搜索的提示。
func (contentPane *ContentPane) webTyping() bool {
	return contentPane.searchMode.Get() == launcher.ModeWeb &&
		strings.TrimSpace(contentPane.query.Get()) != ""
}

// emptyStateShown 报告是否显示空态：加载中、网页模式正在输入或有查询但
// 没有任何条目时。
func (contentPane *ContentPane) emptyStateShown() bool {
	return contentPane.loadingApps() || len(contentPane.visibleItems()) == 0
}

// emptyIcon 是空态的图标：加载应用时用应用图标，网页模式用搜索引擎图标，
// 其余用当前模式或搜索。颜色只作用于 SVG 图标。
func (contentPane *ContentPane) emptyIcon() (ui.ImageSource, style.Color) {
	if contentPane.loadingApps() {
		return icons.Apps, style.Color{}
	}
	if contentPane.loadingFiles() || contentPane.fileError() != "" {
		return icons.Files, style.Color{}
	}
	if contentPane.webTyping() {
		engine := launcher.FindSearchEngine(contentPane.engines.Get(), contentPane.searchEngine.Get())
		return engine.Icon, engine.IconColor
	}
	if contentPane.query.Get() == "" {
		return launcher.ModeIcon(contentPane.searchMode.Get()), style.Color{}
	}
	return icons.Search, style.Color{}
}

// emptyText 是空态的提示文本。
func (contentPane *ContentPane) emptyText() string {
	switch {
	case contentPane.loadingApps():
		return locales.LoadingApps()
	case contentPane.loadingFiles():
		return locales.FilesIndexing()
	case contentPane.fileError() == files.ErrorAccessDenied:
		return locales.FilesNeedAdmin()
	case contentPane.fileError() != "":
		return locales.FilesIndexFailed()
	case contentPane.webTyping():
		engine := launcher.FindSearchEngine(contentPane.engines.Get(), contentPane.searchEngine.Get())
		return locales.WebSearchHint(engine.Name)
	case contentPane.query.Get() == "":
		if contentPane.isClipboardMode() {
			return locales.ClipboardEmpty()
		}
		if contentPane.searchMode.Get() == launcher.ModeApps {
			return locales.NoResults()
		}
		return locales.TypeToSearch()
	default:
		return locales.NoResults()
	}
}

// ActivateSelected 激活当前选中项，供输入框的 Enter 调用。
func (contentPane *ContentPane) ActivateSelected() {
	selected := contentPane.selected.Peek()
	for _, item := range contentPane.visibleItems() {
		if item.Id == selected {
			contentPane.activateItem(item)
			return
		}
	}
}

// activateItem 把行的激活交给 app；app 决定是启动应用还是执行其他动作。
func (contentPane *ContentPane) activateItem(item launcher.ContentItem) {
	if contentPane.activate != nil {
		contentPane.activate(item)
	}
}

// SelectedItem 返回当前选中的可见条目；没有选中或列表为空时返回 false。
// 它读取信号，适合在绑定或事件处理器里调用。
func (contentPane *ContentPane) SelectedItem() (launcher.ContentItem, bool) {
	selected := contentPane.selected.Get()
	for _, item := range contentPane.visibleItems() {
		if item.Id == selected {
			return item, true
		}
	}
	return launcher.ContentItem{}, false
}

// moveSelection 把选中项移动 delta 格（+1 向下，-1 向上）。没有选中项时
// 向下选第一项、向上选最后一项，到两端后环绕。
func (contentPane *ContentPane) moveSelection(delta int) {
	items := contentPane.visibleItems()
	if len(items) == 0 {
		return
	}
	next := 0
	if i := slices.IndexFunc(items, func(item launcher.ContentItem) bool {
		return item.Id == contentPane.selected.Peek()
	}); i >= 0 {
		next = (i + delta + len(items)) % len(items)
	} else if delta < 0 {
		next = len(items) - 1
	}
	contentPane.selected.Set(items[next].Id)
	// 键盘接近列表末尾时提前加载下一页，不等真正滚到最后一行。
	if contentPane.filesHasMore != nil && contentPane.filesHasMore.Peek() &&
		contentPane.loadMore != nil && next >= len(items)-50 {
		contentPane.requestLoadMore()
	}
}

// rowContent 是一行：左侧图标，中间名称与路径，右侧更新时间与大小。
// 路径为空时不显示；Size 为 -1、时间为零值时不显示对应项。行的外框、
// 内边距、hover 与选中底色由 List 的 RowStyle 负责。
func (contentPane *ContentPane) rowContent(contentItem launcher.ContentItem, row ui.ListRow) {
	// 单击与 Enter/双击走同一个激活入口。
	row.Element().OnClick(func() { contentPane.activateItem(contentItem) })
	contentPane.attachContextMenu(contentItem, row)
	contentPane.rowIcon(contentItem)
	ui.Column().Style(design.RowBody).Children(func() {
		if len(contentItem.Highlights) > 0 {
			ui.Spans(highlightSpans(contentItem.Name, contentItem.Highlights)).Style(design.RowTitle)
		} else {
			ui.Text(contentItem.Name).Style(design.RowTitle)
		}
		if path := strings.TrimSpace(contentItem.Path); path != "" {
			ui.Text(path).Style(design.RowDetail)
		}
	})
	if contentItem.Size >= 0 || !contentItem.LatestTime.IsZero() {
		ui.Column().Style(design.RowMeta).Children(func() {
			if !contentItem.LatestTime.IsZero() {
				ui.Text(formatTime(contentItem.LatestTime)).Style(design.RowMetaText)
			}
			if contentItem.Size >= 0 {
				ui.Text(formatSize(contentItem.Size)).Style(design.RowMetaText)
			}
		})
	}
}

// rowIcon 优先显示异步图标：行第一次出现时才创建该键的图标信号并开始
// 加载，图片到达前用应用图标占位。静态图标按 IconColor 上色，位图保留
// 自身颜色。
func (contentPane *ContentPane) rowIcon(contentItem launcher.ContentItem) {
	if contentItem.IconKey == "" || contentPane.icon == nil {
		contentIcon(contentItem.Icon, contentItem.IconColor)
		return
	}
	// List 只构建可见行，所以这里也只创建和加载真正会显示的图标信号。
	sig := contentPane.icon(contentItem.IconKey)
	if sig == nil {
		contentIcon(contentItem.Icon, contentItem.IconColor)
		return
	}
	ui.Image(func() ui.ImageSource {
		if src := sig.Get(); src != nil {
			return src
		}
		return icons.Apps
	}).Style(design.RowIcon)
}

// formatTime 按时间自身的时区显示到分钟。
func formatTime(t time.Time) string {
	return t.Format("2006-01-02 15:04")
}

// formatSize 以 1024 为进制把字节数格式化为 B、KB、MB 等，保留一位小数。
func formatSize(size int64) string {
	const unit = 1024
	if size < unit {
		return fmt.Sprintf("%d B", size)
	}
	div, exp := int64(unit), 0
	for m := size / unit; m >= unit; m /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(size)/float64(div), "KMGTPE"[exp])
}
