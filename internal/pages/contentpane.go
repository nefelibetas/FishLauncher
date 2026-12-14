package pages

import (
	"fishlauncher/internal/launcher"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type ContentPane struct {
	searchMode *ui.Signal[launcher.SearchMode]
	actions    *ui.Signal[[]launcher.ContentItem]
	results    *ui.Signal[[]launcher.ContentItem]
}

var (
	contentStyle = style.Of(
		style.Height(style.Fill),
		style.Width(style.Fill),
	)
	itemStyle = style.Of(
		style.Width(style.Fill),
	)
)

func NewContentPane(searchMode *ui.Signal[launcher.SearchMode], actions *ui.Signal[[]launcher.ContentItem], results *ui.Signal[[]launcher.ContentItem]) *ContentPane {
	return &ContentPane{
		searchMode: searchMode,
		actions:    actions,
		results:    results,
	}
}

func (contentPane *ContentPane) View() ui.Element {
	return ui.ScrollView().Style(contentStyle).Children(func() {
		// ui.For()
	})
}

func (contentPane *ContentPane) contentItem(contentItem launcher.ContentItem) ui.Element {
	return ui.Row().Style(itemStyle).Children(func() {
		// ui.Icon(contentItem.Icon)
	})
}
