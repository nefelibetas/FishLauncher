package search

import (
	"bufio"
	_ "embed"
	"strings"
	"sync"
	"unicode/utf8"
)

// phraseSource 是过滤后的词组拼音修正表，来源和生成规则见文件头。
//
//go:embed phrases.txt
var phraseSource string

type phraseTable struct {
	readings  map[string][][]string
	maxLength int
}

var loadPhrases = sync.OnceValue(func() phraseTable {
	table := phraseTable{readings: make(map[string][][]string, 4096)}
	scanner := bufio.NewScanner(strings.NewReader(phraseSource))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		phrase, rest, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		phrase = strings.TrimSpace(phrase)
		if phrase == "" {
			continue
		}
		readings := make([][]string, 0, 2)
		seen := make(map[string]bool, 2)
		for option := range strings.SplitSeq(rest, "|") {
			syllables := strings.Fields(option)
			if len(syllables) == 0 {
				continue
			}
			for i := range syllables {
				syllables[i] = normalizePinyin(syllables[i])
			}
			key := strings.Join(syllables, " ")
			if seen[key] {
				continue
			}
			seen[key] = true
			readings = append(readings, syllables)
		}
		if len(readings) == 0 {
			continue
		}
		table.readings[phrase] = readings
		if length := utf8.RuneCountInString(phrase); length > table.maxLength {
			table.maxLength = length
		}
	}
	return table
})

func phrases() phraseTable {
	return loadPhrases()
}
