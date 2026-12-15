package pages

import (
	"fishlauncher/internal/design"
	"fishlauncher/internal/launcher"

	"github.com/egoist/mygo/ui"
)

// highlightSpans 按 rune 下标把名称切成普通段和高亮段，交给 ui.Spans
// 排版；范围越界时会被裁剪，重叠范围只保留并集。
func highlightSpans(text string, ranges []launcher.HighlightRange) []ui.Span {
	runes := []rune(text)
	if len(runes) == 0 {
		return []ui.Span{{Text: ""}}
	}
	spans := make([]ui.Span, 0, len(ranges)*2+1)
	position := 0
	for _, highlight := range ranges {
		start := max(0, min(len(runes), highlight.Start))
		end := max(0, min(len(runes), highlight.End))
		if end <= start || end <= position {
			continue
		}
		if start < position {
			start = position
		}
		if start > position {
			spans = append(spans, ui.Span{Text: string(runes[position:start])})
		}
		spans = append(spans, ui.Span{
			Text:  string(runes[start:end]),
			Style: design.RowHighlight,
		})
		position = end
	}
	if position < len(runes) {
		spans = append(spans, ui.Span{Text: string(runes[position:])})
	}
	if len(spans) == 0 {
		return []ui.Span{{Text: text}}
	}
	return spans
}
