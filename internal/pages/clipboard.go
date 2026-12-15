package pages

import (
	"fmt"
	"strconv"
	"strings"
	"sync/atomic"
	"unicode/utf8"

	"fishlauncher/internal/clipboard"
	"fishlauncher/internal/design"
	"fishlauncher/internal/icons"
	"fishlauncher/internal/launcher"
	"fishlauncher/locales"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// clipboardPreview 保存当前选中剪贴板条目的异步图片预览状态。
type clipboardPreview struct {
	entries    *ui.Signal[[]clipboard.Entry]
	selected   *ui.Signal[launcher.ItemId]
	image      *ui.Signal[*ui.Bitmap]
	loading    *ui.Signal[bool]
	generation atomic.Uint64
}

func newClipboardPreview(entries *ui.Signal[[]clipboard.Entry], selected *ui.Signal[launcher.ItemId]) *clipboardPreview {
	return &clipboardPreview{
		entries:  entries,
		selected: selected,
		image:    ui.NewSignal[*ui.Bitmap](nil),
		loading:  ui.NewSignal(false),
	}
}

// clipboardView 建立剪贴板模式的内容区：左侧历史列表，右侧选中项预览。
func (contentPane *ContentPane) clipboardView() {
	ui.Show(func() bool { return len(contentPane.visibleItems()) == 0 }, func() {
		contentPane.emptyStateView()
	}, func() {
		ui.Row().Style(design.ClipboardSplit).Children(func() {
			ui.Column().Style(design.ClipboardListColumn).Children(func() {
				contentPane.newList(contentPane.clipboardRowContent)
				contentPane.watchScrollSelected()
			})
			ui.Box().Style(design.ClipboardDivider)
			contentPane.clipboardPreviewView()
		})
	})
}

// clipboardRowContent 建立剪贴板历史的一行。单击只选中以刷新右侧预览，
// 双击或 Enter 才复制回剪贴板；点击后把焦点还给搜索框。
func (contentPane *ContentPane) clipboardRowContent(item launcher.ContentItem, row ui.ListRow) {
	row.Element().OnClick(func() {
		if contentPane.refocus != nil {
			contentPane.refocus()
		}
	})
	contentPane.attachContextMenu(item, row)
	contentPane.rowIcon(item)
	ui.Column().Style(design.RowBody).Children(func() {
		ui.Text(item.Name).Style(design.RowTitle)
	})
	if !item.LatestTime.IsZero() {
		ui.Text(formatTime(item.LatestTime)).Style(design.RowMetaText)
	}
}

// clipboardPreviewView 建立右侧预览列；选中项变化时异步加载图片预览。
func (contentPane *ContentPane) clipboardPreviewView() {
	post := ui.Current().Post
	ui.Watch(
		func() launcher.ItemId { return contentPane.selected.Get() },
		func(id, _ launcher.ItemId) {
			contentPane.preview.load(id, post)
		},
	)
	ui.Column().Style(design.ClipboardPreview).Children(func() {
		ui.Dynamic(func() {
			entry, ok := contentPane.selectedClipboardEntry()
			if !ok {
				return
			}
			contentPane.clipboardPreviewContent(entry)
		})
	})
}

// load 为选中条目加载图片缩略图。generation 丢弃已经过期的解码结果。
func (preview *clipboardPreview) load(id launcher.ItemId, post func(func())) {
	generation := preview.generation.Add(1)
	entry, ok := findClipboardEntry(preview.entries.Peek(), id)
	if !ok || entry.Kind != clipboard.KindImage || len(entry.ImagePNG()) == 0 {
		preview.loading.Set(false)
		preview.image.Set(nil)
		return
	}
	pngData := entry.ImagePNG()
	preview.loading.Set(true)
	preview.image.Set(nil)
	go func() {
		bitmap, err := ui.DecodeBitmapScaled(pngData, design.ClipboardPreviewSide)
		post(func() {
			if preview.generation.Load() != generation {
				return
			}
			preview.loading.Set(false)
			if err != nil {
				preview.image.Set(nil)
				return
			}
			preview.image.Set(bitmap)
		})
	}()
}

// findClipboardEntry 按 ContentItem ID 在历史条目里查找对应快照。
func findClipboardEntry(entries []clipboard.Entry, id launcher.ItemId) (clipboard.Entry, bool) {
	raw := string(id)
	const prefix = "clipboard:"
	if !strings.HasPrefix(raw, prefix) {
		return clipboard.Entry{}, false
	}
	key := strings.TrimPrefix(raw, prefix)
	for _, entry := range entries {
		if entry.ID == key {
			return entry, true
		}
	}
	return clipboard.Entry{}, false
}

// selectedClipboardEntry 查找当前选中项对应的完整快照。只跟随 selected，
// 历史追加新条目时不重建当前预览。
func (contentPane *ContentPane) selectedClipboardEntry() (clipboard.Entry, bool) {
	return findClipboardEntry(contentPane.clipboardEntries.Peek(), contentPane.selected.Get())
}

// clipboardPreviewContent 建立选中条目的标题、内容预览和元数据。
func (contentPane *ContentPane) clipboardPreviewContent(entry clipboard.Entry) {
	ui.Row().Style(design.ClipboardPreviewHeader).Children(func() {
		iconElement(clipboardKindIcon(entry.Kind), clipboardKindColor(entry.Kind), design.ClipboardPreviewKindIcon)
		ui.Text(clipboardKindLabel(entry.Kind)).Style(design.ClipboardPreviewTitle)
		ui.Box().Style(style.Grow(1))
		ui.Text(formatTime(entry.CapturedAt)).Style(design.RowMetaText)
	})
	ui.ScrollView().Style(design.ClipboardPreviewScroll).Children(func() {
		ui.Column().Style(design.ClipboardPreviewContent).Children(func() {
			contentPane.clipboardPreviewVisual(entry)
			clipboardPreviewMetadata(entry)
		})
	})
}

// clipboardPreviewVisual 按条目的主要类型展示内容预览。
func (contentPane *ContentPane) clipboardPreviewVisual(entry clipboard.Entry) {
	switch entry.Kind {
	case clipboard.KindImage:
		ui.Box().Style(design.ClipboardPreviewImageBox).Children(func() {
			ui.Dynamic(func() {
				if bitmap := contentPane.preview.image.Get(); bitmap != nil {
					ui.Image(bitmap).Fit(ui.Contain).Style(design.ClipboardPreviewImage)
					return
				}
				if contentPane.preview.loading.Get() {
					ui.Text(locales.ClipboardLoadingPreview()).Style(design.ClipboardPreviewPlaceholder)
					return
				}
				ui.Text(locales.ClipboardNoPreview()).Style(design.ClipboardPreviewPlaceholder)
			})
		})
	case clipboard.KindFiles:
		ui.Box().Style(design.ClipboardPreviewBox).Children(func() {
			if len(entry.Files) == 0 {
				ui.Text(locales.ClipboardNoPreview()).Style(design.ClipboardPreviewPlaceholder)
				return
			}
			for _, file := range entry.Files {
				clipboardFileRow(file)
			}
		})
	case clipboard.KindText:
		previewClipboardText(entry.Text())
	default:
		previewClipboardText(entry.Text())
	}
}

func previewClipboardText(text string) {
	ui.Box().Style(design.ClipboardPreviewBox).Children(func() {
		if text == "" {
			ui.Text(locales.ClipboardNoPreview()).Style(design.ClipboardPreviewPlaceholder)
			return
		}
		ui.Text(text).Style(design.ClipboardPreviewText)
	})
}

func clipboardFileRow(file clipboard.FileInfo) {
	ui.Row().Style(design.ClipboardFileRow).Children(func() {
		ui.Icon(icons.Files).Style(design.RowIcon)
		ui.Column().Style(design.RowBody).Children(func() {
			ui.Text(file.Name).Style(design.RowTitle)
			if file.Path != "" && file.Path != file.Name {
				ui.Text(file.Path).Style(design.RowDetail)
			}
		})
		sizeText := "—"
		if file.Missing {
			sizeText = locales.ClipboardFileMissing()
		} else if file.Size >= 0 {
			sizeText = formatSize(file.Size)
		}
		ui.Text(sizeText).Style(design.RowMetaText)
	})
}

// clipboardPreviewMetadata 展示选中条目的元数据。
func clipboardPreviewMetadata(entry clipboard.Entry) {
	ui.Column().Style(design.ClipboardPreviewContent).Children(func() {
		ui.Text(locales.ClipboardMetadata()).Style(design.ClipboardSectionLabel)
		clipboardMetaRow(locales.ClipboardCapturedAt(), formatTime(entry.CapturedAt))
		switch entry.Kind {
		case clipboard.KindText, clipboard.KindOther:
			text := entry.Text()
			clipboardMetaRow(locales.ClipboardSize(), formatSize(int64(len(text))))
			clipboardMetaRow(locales.ClipboardCharacters(), strconv.Itoa(utf8.RuneCountInString(text)))
			clipboardMetaRow(locales.ClipboardLines(), strconv.Itoa(clipboardLineCount(text)))
		case clipboard.KindImage:
			if entry.ImageWidth > 0 && entry.ImageHeight > 0 {
				clipboardMetaRow(locales.ClipboardDimensions(), fmt.Sprintf("%d × %d", entry.ImageWidth, entry.ImageHeight))
			}
			if entry.ImageSize > 0 {
				clipboardMetaRow(locales.ClipboardSize(), formatSize(entry.ImageSize))
			}
		case clipboard.KindFiles:
			clipboardMetaRow(locales.ClipboardFileCount(), strconv.Itoa(len(entry.Files)))
			var total int64
			known := true
			for _, file := range entry.Files {
				if file.Size < 0 {
					known = false
					continue
				}
				total += file.Size
			}
			sizeText := "—"
			if known || total > 0 {
				sizeText = formatSize(total)
			}
			clipboardMetaRow(locales.ClipboardTotalSize(), sizeText)
		}
	})
}

func clipboardMetaRow(label, value string) {
	ui.Row().Style(design.ClipboardMetaRow).Children(func() {
		ui.Text(label).Style(design.ClipboardMetaLabel)
		ui.Text(value).Style(design.ClipboardMetaValue)
	})
}

func clipboardLineCount(text string) int {
	if text == "" {
		return 0
	}
	return strings.Count(text, "\n") + 1
}

func clipboardKindIcon(kind clipboard.Kind) *ui.SVG {
	switch kind {
	case clipboard.KindFiles:
		return icons.Files
	case clipboard.KindImage:
		return icons.Image
	default:
		return icons.Clipboard
	}
}

func clipboardKindColor(kind clipboard.Kind) style.Color {
	switch kind {
	case clipboard.KindFiles:
		return design.Warning
	case clipboard.KindImage:
		return design.Success
	default:
		return design.Accent
	}
}

func clipboardKindLabel(kind clipboard.Kind) string {
	switch kind {
	case clipboard.KindText:
		return locales.ClipboardText()
	case clipboard.KindImage:
		return locales.ClipboardImage()
	case clipboard.KindFiles:
		return locales.ClipboardFiles()
	default:
		return locales.ClipboardOther()
	}
}
