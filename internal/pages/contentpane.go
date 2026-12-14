package pages

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"fishlauncher/internal/design"
	"fishlauncher/internal/launcher"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ContentPane 展示启动器的主内容区。
//
// 它只通过信号与外部通信：query 和 searchMode 决定展示动作项还是搜索结果，
// actions、results 是两种列表的数据，selected 与 app 共享当前选中项。
type ContentPane struct {
	query      *ui.Signal[string]
	searchMode *ui.Signal[launcher.SearchMode]
	actions    *ui.Signal[[]launcher.ContentItem]
	results    *ui.Signal[[]launcher.ContentItem]
	selected   *ui.Signal[launcher.ItemId]
}

// NewContentPane 连接 app 创建并持有的信号：前四个只读，selected 由键盘
// 导航写入，app 也用它读取当前选中项。
func NewContentPane(
	query *ui.Signal[string],
	searchMode *ui.Signal[launcher.SearchMode],
	actions *ui.Signal[[]launcher.ContentItem],
	results *ui.Signal[[]launcher.ContentItem],
	selected *ui.Signal[launcher.ItemId],
) *ContentPane {
	return &ContentPane{
		query:      query,
		searchMode: searchMode,
		actions:    actions,
		results:    results,
		selected:   selected,
	}
}

// View 建立列表、键盘导航和选中项。
//
// ↑/↓ 注册为窗口快捷键：单行输入框不消费这两个键，所以焦点留在搜索框时也
// 能移动选中项。←/→ 不注册，交给 TextInput 原生的光标移动。
func (contentPane *ContentPane) View() ui.Element {
	ui.Shortcut(0, ui.KeyDown, func() { contentPane.moveSelection(1) })
	ui.Shortcut(0, ui.KeyUp, func() { contentPane.moveSelection(-1) })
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
	return ui.ScrollView().Style(design.Content).Children(func() {
		ui.For(contentPane.visibleItems, func(item launcher.ContentItem) launcher.ItemId {
			return item.Id
		}, func(item launcher.ContentItem) {
			contentPane.contentItem(item)
		})
	})
}

// actionsShown 报告是否展示动作项：默认模式且 Query 为空。
func (contentPane *ContentPane) actionsShown() bool {
	return contentPane.query.Get() == "" && contentPane.searchMode.Get() == launcher.DefaultMode
}

// visibleItems 返回当前展示的条目：默认模式且 Query 为空时显示动作项，
// 其余情况显示搜索结果；非默认模式且 Query 为空时返回 nil（空态）。
func (contentPane *ContentPane) visibleItems() []launcher.ContentItem {
	if contentPane.actionsShown() {
		return contentPane.actions.Get()
	}
	if contentPane.query.Get() != "" {
		return contentPane.results.Get()
	}
	return nil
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
}

// contentItem 是一行：左侧图标，中间名称与路径，右侧更新时间与大小。
// 路径为空时不显示；Size 为 -1、时间为零值时不显示对应项。
func (contentPane *ContentPane) contentItem(contentItem launcher.ContentItem) ui.Element {
	// 选中底色用绑定，只随 selected 重绘相关的行。
	row := ui.Row().Style(design.Row).Style(style.Dynamic(func() style.Attr {
		if contentPane.selected.Get() == contentItem.Id {
			return design.RowSelected
		}
		return style.Attr{}
	})).Children(func() {
		contentIcon(contentItem.Icon, contentItem.IconColor)
		ui.Column().Style(design.RowBody).Children(func() {
			ui.Text(contentItem.Name).Style(design.RowTitle)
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
	})
	// 选中项变化时把它滚进视野；默认只在看不见时滚动，可见的行不动。
	ui.Watch(
		func() bool { return contentPane.selected.Get() == contentItem.Id },
		func(on, _ bool) {
			if on {
				row.ScrollIntoView(ui.ScrollIntoViewOptions{})
			}
		},
	)
	return row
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

// contentIcon 显示条目的图标：SVG 用 Icon，按 IconColor 上色，
// 零值跟随文本颜色；位图用 Image，保留自身颜色。
func contentIcon(src ui.ImageSource, color style.Color) {
	switch icon := src.(type) {
	case *ui.SVG:
		if color.IsSet() {
			ui.Icon(icon).Style(design.RowIcon, style.TextColor(color))
			return
		}
		ui.Icon(icon).Style(design.RowIcon)
	case *ui.Bitmap:
		ui.Image(icon).Style(design.RowIcon)
	}
}
