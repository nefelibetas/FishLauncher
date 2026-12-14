package pages

import (
	"fmt"
	"strings"
	"time"

	"fishlauncher/internal/design"
	"fishlauncher/internal/launcher"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type ContentPane struct {
	query      *ui.Signal[string]
	searchMode *ui.Signal[launcher.SearchMode]
	actions    *ui.Signal[[]launcher.ContentItem]
	results    *ui.Signal[[]launcher.ContentItem]
}

func NewContentPane(
	query *ui.Signal[string],
	searchMode *ui.Signal[launcher.SearchMode],
	actions *ui.Signal[[]launcher.ContentItem],
	results *ui.Signal[[]launcher.ContentItem],
) *ContentPane {
	return &ContentPane{
		query:      query,
		searchMode: searchMode,
		actions:    actions,
		results:    results,
	}
}

func (contentPane *ContentPane) View() ui.Element {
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
// 其余情况显示搜索结果。
func (contentPane *ContentPane) visibleItems() []launcher.ContentItem {
	if contentPane.actionsShown() {
		return contentPane.actions.Get()
	}
	if contentPane.query.Get() != "" {
		return contentPane.results.Get()
	}
	return nil
}

func (contentPane *ContentPane) contentItem(contentItem launcher.ContentItem) ui.Element {
	return ui.Row().Style(design.Row).Children(func() {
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
}

// formatTime 返回条目最后更新时间的显示文本。
func formatTime(t time.Time) string {
	return t.Format("2006-01-02 15:04")
}

// formatSize 把字节数格式化为 B、KB、MB 等。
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
