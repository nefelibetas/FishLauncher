package search

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	formPartFull = iota
	formPartInitials
	formPartWord
)

// match 返回字段的匹配层级和对应原文范围。调用方负责叠加字段权重。
func (field fieldIndex) match(q, qc string, tokens []string) (int, []Range, bool) {
	whole := []Range{{0, utf8.RuneCountInString(field.text)}}
	// 原文和拼音形式的精确匹配优先于任何前缀。
	if q == field.lower || qc == field.compact {
		return tierExact, whole, true
	}
	if score, ranges, ok := field.matchForms(tierExact, false, func(form form) (int, int, int, bool) {
		switch {
		case form.full != "" && qc == form.full:
			return formPartFull, 0, len(form.full), true
		case form.initials != "" && qc == form.initials:
			return formPartInitials, 0, len(form.initials), true
		case form.wordInitials != "" && qc == form.wordInitials:
			return formPartWord, 0, len(form.wordInitials), true
		}
		return 0, 0, 0, false
	}); ok {
		return score, ranges, true
	}

	if strings.HasPrefix(field.lower, q) {
		return tierOriginalPrefix, field.lowerRanges(0, len(q)), true
	}
	if strings.HasPrefix(field.compact, qc) {
		return tierOriginalPrefix, field.compactRanges(0, len(qc)), true
	}
	if score, ranges, ok := field.matchForms(tierPinyinPrefix, false, func(form form) (int, int, int, bool) {
		if form.full != "" && strings.HasPrefix(form.full, qc) {
			return formPartFull, 0, len(qc), true
		}
		return 0, 0, 0, false
	}); ok {
		return score, ranges, true
	}
	if score, ranges, ok := field.matchForms(tierInitialsPrefix, false, func(form form) (int, int, int, bool) {
		switch {
		case strings.HasPrefix(form.initials, qc):
			return formPartInitials, 0, len(qc), true
		case strings.HasPrefix(form.wordInitials, qc):
			return formPartWord, 0, len(qc), true
		}
		return 0, 0, 0, false
	}); ok {
		return score, ranges, true
	}

	// 多词查询按顺序匹配拉丁词首，例如 "vs code"。
	if len(tokens) >= 2 && matchWords(tokens, field.words) {
		return tierWordPrefix, whole, true
	}

	if index := strings.Index(field.lower, q); index >= 0 {
		return tierOriginalContains, field.lowerRanges(index, index+len(q)), true
	}
	if index := strings.Index(field.compact, qc); index >= 0 {
		return tierOriginalContains, field.compactRanges(index, index+len(qc)), true
	}
	// 单字符拼音包含会命中太多条目，只在查询至少两个字符时启用。
	// 包含匹配只看默认读音：多音字的异读常把无关的字读成目标音，例如
	// “相机”的“相”可读 xiang，却也可能被读成 xiangwei，“we”不应命中它。
	if utf8.RuneCountInString(qc) >= 2 {
		if score, ranges, ok := field.matchForms(tierPinyinContains, true, func(form form) (int, int, int, bool) {
			if form.full == "" {
				return 0, 0, 0, false
			}
			if index := strings.Index(form.full, qc); index >= 0 {
				return formPartFull, index, index + len(qc), true
			}
			return 0, 0, 0, false
		}); ok {
			return score, ranges, true
		}
		if score, ranges, ok := field.matchForms(tierInitialsContains, true, func(form form) (int, int, int, bool) {
			if index := strings.Index(form.initials, qc); index >= 0 {
				return formPartInitials, index, index + len(qc), true
			}
			if index := strings.Index(form.wordInitials, qc); index >= 0 {
				return formPartWord, index, index + len(qc), true
			}
			return 0, 0, 0, false
		}); ok {
			return score, ranges, true
		}
	}
	return 0, nil, false
}

// matchForms 在一组拼音形式中挑选分数最低的命中，并把形式内的字节范围
// 映射回原文字符范围。primaryOnly 用于包含匹配。
func (field fieldIndex) matchForms(base int, primaryOnly bool, pick func(form) (int, int, int, bool)) (int, []Range, bool) {
	best := -1
	var bestRanges []Range
	for _, form := range field.forms {
		if primaryOnly && form.secondary {
			continue
		}
		part, start, end, ok := pick(form)
		if !ok {
			continue
		}
		score := base
		if form.secondary {
			score += secondaryPenalty
		}
		if best < 0 || score < best {
			best = score
			bestRanges = field.formRanges(form, part, start, end)
		}
	}
	return best, bestRanges, best >= 0
}

// formRanges 把拼音形式里的命中字节范围映射回原文字符范围，并合并相邻
// 范围。别名形式没有分段映射时回退到整段文本。
func (field fieldIndex) formRanges(form form, part, start, end int) []Range {
	whole := []Range{{0, utf8.RuneCountInString(field.text)}}
	if start >= end || len(form.segments) == 0 {
		return whole
	}
	ranges := make([]Range, 0, len(form.segments))
	for _, segment := range form.segments {
		var partStart, partEnd int
		switch part {
		case formPartFull:
			partStart, partEnd = segment.fullStart, segment.fullEnd
		case formPartInitials:
			partStart, partEnd = segment.initialsStart, segment.initialsEnd
		case formPartWord:
			partStart, partEnd = segment.wordStart, segment.wordEnd
		}
		if partStart >= partEnd || end <= partStart || start >= partEnd {
			continue
		}
		if n := len(ranges); n > 0 && segment.runeStart <= ranges[n-1].End {
			if segment.runeEnd > ranges[n-1].End {
				ranges[n-1].End = segment.runeEnd
			}
			continue
		}
		ranges = append(ranges, Range{Start: segment.runeStart, End: segment.runeEnd})
	}
	if len(ranges) == 0 {
		return whole
	}
	return ranges
}

// lowerRanges 把 lower 文本里的字节范围映射回原文字符下标。
func (field fieldIndex) lowerRanges(start, end int) []Range {
	first := lowerOffsetToRune(field.text, start)
	last := lowerOffsetToRune(field.text, end)
	if last <= first {
		return []Range{{0, utf8.RuneCountInString(field.text)}}
	}
	return []Range{{Start: first, End: last}}
}

// compactRanges 把 compact 文本里的字节范围映射回原文字符下标。
func (field fieldIndex) compactRanges(start, end int) []Range {
	first := compactOffsetToRune(field.text, start)
	last := compactOffsetToRune(field.text, end)
	if last <= first {
		return []Range{{0, utf8.RuneCountInString(field.text)}}
	}
	return []Range{{Start: first, End: last}}
}

func lowerOffsetToRune(text string, offset int) int {
	if offset <= 0 {
		return 0
	}
	pos, runeIndex := 0, 0
	for _, r := range text {
		lower := strings.ToLower(string(r))
		if pos+len(lower) > offset {
			return runeIndex
		}
		pos += len(lower)
		runeIndex++
	}
	return runeIndex
}

func compactOffsetToRune(text string, offset int) int {
	if offset <= 0 {
		return 0
	}
	pos, runeIndex := 0, 0
	for _, r := range text {
		for _, lowered := range strings.ToLower(string(r)) {
			if !unicode.IsLetter(lowered) && !unicode.IsDigit(lowered) {
				continue
			}
			size := utf8.RuneLen(lowered)
			if pos+size > offset {
				return runeIndex
			}
			pos += size
		}
		runeIndex++
	}
	return runeIndex
}
