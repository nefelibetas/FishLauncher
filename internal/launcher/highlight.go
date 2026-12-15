package launcher

import "strings"

// LiteralHighlights 返回 query 在 text 中所有不重叠的字面命中范围，
// 不区分大小写。用于文件、剪贴板等只做原文匹配的结果。
func LiteralHighlights(text, query string) []HighlightRange {
	query = strings.TrimSpace(query)
	if text == "" || query == "" {
		return nil
	}
	runes := []rune(text)
	queryRunes := []rune(query)
	if len(queryRunes) == 0 || len(queryRunes) > len(runes) {
		return nil
	}
	var ranges []HighlightRange
	for i := 0; i+len(queryRunes) <= len(runes); {
		chunk := string(runes[i : i+len(queryRunes)])
		if strings.EqualFold(chunk, query) {
			ranges = append(ranges, HighlightRange{Start: i, End: i + len(queryRunes)})
			i += len(queryRunes)
			continue
		}
		i++
	}
	return ranges
}
