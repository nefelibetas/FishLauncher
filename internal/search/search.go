// Package search 提供与数据来源无关的本地搜索：文档字段、拼音/首字母
// 索引、分层匹配和稳定排序。应用、文件、剪贴板各自构造 Document。
package search

import (
	"cmp"
	"slices"
	"strings"
	"unicode"
)

// 匹配层级，数值越小越靠前。字段权重会加到层级上。
const (
	tierExact = iota
	tierOriginalPrefix
	tierPinyinPrefix
	tierInitialsPrefix
	tierWordPrefix
	tierOriginalContains
	tierPinyinContains
	tierInitialsContains
)

// secondaryPenalty 是只命中多音字非默认读音时的惩罚，避免把冷僻读音
// 排到正常匹配前面。
const secondaryPenalty = 3

// Field 是文档的一段可搜索文本。
type Field struct {
	Text string
	// Weight 加到匹配层级上：0 为主字段，4 适合路径、正文等次字段。
	Weight int
	// Pinyin 为中文生成全拼和首字母索引；长文本通常关闭。
	Pinyin bool
}

// Document 是一个可搜索条目。Key 由调用方定义，Search 原样返回。
type Document[T comparable] struct {
	Key    T
	Fields []Field
}

// Range 是原文中一段匹配字符的范围，单位为 rune 下标，左闭右开。
type Range struct {
	Start int
	End   int
}

// Match 是搜索结果：Key 指向原文档，Score 越小越靠前，Ranges 是最佳
// 字段里的命中范围。
type Match[T comparable] struct {
	Key    T
	Score  int
	Ranges []Range
}

// Index 是构建完成后只读的搜索索引。
type Index[T comparable] struct {
	entries []entry[T]
}

type entry[T comparable] struct {
	key    T
	fields []fieldIndex
}

type fieldIndex struct {
	text    string
	lower   string
	compact string
	words   []string
	forms   []form
	weight  int
}

// New 为文档构建索引。Field.Text 为空的字段会被忽略；没有有效字段的
// 文档不会进入索引。
func New[T comparable](docs []Document[T]) *Index[T] {
	index := &Index[T]{entries: make([]entry[T], 0, len(docs))}
	for _, doc := range docs {
		e := entry[T]{key: doc.Key, fields: make([]fieldIndex, 0, len(doc.Fields))}
		for _, field := range doc.Fields {
			if strings.TrimSpace(field.Text) == "" {
				continue
			}
			e.fields = append(e.fields, newField(field))
		}
		if len(e.fields) > 0 {
			index.entries = append(index.entries, e)
		}
	}
	return index
}

// Search 返回按匹配层级稳定排序的结果；同层级保持文档原顺序。
func (index *Index[T]) Search(query string) []Match[T] {
	if index == nil {
		return nil
	}
	q := strings.ToLower(strings.TrimSpace(query))
	qc := compact(q)
	if qc == "" {
		return nil
	}
	tokens := splitWords(q)
	matches := make([]Match[T], 0, 16)
	for _, entry := range index.entries {
		best := -1
		var ranges []Range
		for _, field := range entry.fields {
			score, fieldRanges, ok := field.match(q, qc, tokens)
			if !ok {
				continue
			}
			score += field.weight
			if best < 0 || score < best {
				best = score
				ranges = fieldRanges
			}
		}
		if best >= 0 {
			matches = append(matches, Match[T]{Key: entry.key, Score: best, Ranges: ranges})
		}
	}
	if len(matches) == 0 {
		return nil
	}
	slices.SortStableFunc(matches, func(a, b Match[T]) int {
		return cmp.Compare(a.Score, b.Score)
	})
	return matches
}

func newField(field Field) fieldIndex {
	lower := strings.ToLower(field.Text)
	index := fieldIndex{
		text:    field.Text,
		lower:   lower,
		compact: compact(lower),
		words:   splitWords(lower),
		weight:  field.Weight,
	}
	if field.Pinyin {
		index.forms = buildForms(field.Text)
	}
	return index
}

// matchWords 要求 tokens 按顺序匹配 words：每个 token 可以是单词前缀，
// 也可以是若干连续单词的首字母组合，例如 "vs code" 匹配
// "Visual Studio Code"。
func matchWords(tokens, words []string) bool {
	if len(tokens) == 0 || len(words) == 0 {
		return false
	}
	pos := 0
	for _, token := range tokens {
		if token == "" {
			continue
		}
		if pos < len(words) && strings.HasPrefix(words[pos], token) {
			pos++
			continue
		}
		// 尝试用连续单词的首字母拼出 token：VS = Visual + Studio。
		initials := ""
		found := false
		for i := pos; i < len(words) && len(initials) < len(token); i++ {
			initials += firstRune(words[i])
			if initials == token {
				pos = i + 1
				found = true
				break
			}
			if !strings.HasPrefix(token, initials) {
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// compact 去掉空格、标点等分隔符，只保留字母和数字，用于忽略分隔差异。
func compact(s string) string {
	var builder strings.Builder
	builder.Grow(len(s))
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			builder.WriteRune(unicode.ToLower(r))
		}
	}
	return builder.String()
}

// splitWords 按非字母数字字符切分，并转成小写。
func splitWords(s string) []string {
	words := make([]string, 0, 4)
	start := -1
	runes := []rune(s)
	for i, r := range runes {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			if start < 0 {
				start = i
			}
			continue
		}
		if start >= 0 {
			words = append(words, strings.ToLower(string(runes[start:i])))
			start = -1
		}
	}
	if start >= 0 {
		words = append(words, strings.ToLower(string(runes[start:])))
	}
	return words
}
