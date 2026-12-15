package search

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/mozillazg/go-pinyin"
)

// maxForms 限制一份文本生成的读音组合数量，避免多音字笛卡尔积过大。
const maxForms = 8

type unitKind uint8

const (
	unitSyllables unitKind = iota
	unitLatin
)

// unit 是索引构建时的一段选择：汉字/词组给出音节序列，拉丁词给出整词。
// start/end 是它在原文中的 rune 下标范围，用于把拼音命中映射回原文。
type unit struct {
	kind         unitKind
	start, end   int
	alternatives [][]string
	primary      []bool
}

// formSegment 把一份拼音形式中的一段字节范围映射回原文 rune 范围。
type formSegment struct {
	runeStart, runeEnd         int
	fullStart, fullEnd         int
	initialsStart, initialsEnd int
	wordStart, wordEnd         int
}

// form 是一份拼音形式，包含全拼、逐字首字母和逐词首字母。
type form struct {
	full         string
	initials     string
	wordInitials string
	// secondary 表示这份形式只来自多音字的非默认读音。
	secondary bool
	// segments 按原文顺序保存形式字符串到原文的映射；别名形式为空，
	// 高亮时回退为整段文本。
	segments []formSegment
}

// buildForms 把文本转成拼音形式。词组优先使用短语修正表，查不到时逐字
// 取多音字读音；拉丁字母和数字原样保留。
func buildForms(text string) []form {
	units := parseUnits(text)
	if len(units) == 0 {
		return nil
	}
	forms := make([]form, 0, maxForms)
	seen := make(map[string]int, maxForms)
	addForm := func(full, initials, wordInitials string, secondary bool, segments []formSegment) {
		if len(forms) >= maxForms || (full == "" && initials == "" && wordInitials == "") {
			return
		}
		key := full + "\x00" + initials + "\x00" + wordInitials
		if index, ok := seen[key]; ok {
			// 同一形式既是默认读音又是异读时，保留默认属性。
			if forms[index].secondary && !secondary {
				forms[index].secondary = false
				forms[index].segments = segments
			}
			return
		}
		seen[key] = len(forms)
		forms = append(forms, form{
			full:         full,
			initials:     initials,
			wordInitials: wordInitials,
			secondary:    secondary,
			segments:     segments,
		})
	}
	var walk func(int, string, string, string, []formSegment, bool)
	walk = func(i int, full, initials, wordInitials string, segments []formSegment, secondary bool) {
		if len(forms) >= maxForms {
			return
		}
		if i == len(units) {
			addForm(full, initials, wordInitials, secondary, segments)
			return
		}
		current := units[i]
		for j, alternative := range current.alternatives {
			nextFull, nextInitials, nextWordInitials := full, initials, wordInitials
			segs := make([]formSegment, len(segments), len(segments)+max(1, current.end-current.start))
			copy(segs, segments)
			switch current.kind {
			case unitLatin:
				word := alternative[0]
				first := true
				runeIndex := current.start
				for offset, r := range word {
					size := utf8.RuneLen(r)
					chunk := word[offset : offset+size]
					seg := formSegment{runeStart: runeIndex, runeEnd: runeIndex + 1}
					seg.fullStart = len(nextFull)
					nextFull += chunk
					seg.fullEnd = len(nextFull)
					seg.initialsStart = len(nextInitials)
					nextInitials += chunk
					seg.initialsEnd = len(nextInitials)
					if first {
						seg.wordStart = len(nextWordInitials)
						nextWordInitials += firstRune(word)
						seg.wordEnd = len(nextWordInitials)
						first = false
					}
					segs = append(segs, seg)
					runeIndex++
				}
			default:
				if len(alternative) == current.end-current.start {
					for k, syllable := range alternative {
						seg := formSegment{runeStart: current.start + k, runeEnd: current.start + k + 1}
						seg.fullStart = len(nextFull)
						nextFull += syllable
						seg.fullEnd = len(nextFull)
						initial := firstRune(syllable)
						seg.initialsStart = len(nextInitials)
						nextInitials += initial
						seg.initialsEnd = len(nextInitials)
						seg.wordStart = len(nextWordInitials)
						nextWordInitials += initial
						seg.wordEnd = len(nextWordInitials)
						segs = append(segs, seg)
					}
				} else {
					var initials, wordInitials strings.Builder
					for _, syllable := range alternative {
						initials.WriteString(firstRune(syllable))
						wordInitials.WriteString(firstRune(syllable))
					}
					seg := formSegment{runeStart: current.start, runeEnd: current.end}
					seg.fullStart = len(nextFull)
					nextFull += strings.Join(alternative, "")
					seg.fullEnd = len(nextFull)
					seg.initialsStart = len(nextInitials)
					nextInitials += initials.String()
					seg.initialsEnd = len(nextInitials)
					seg.wordStart = len(nextWordInitials)
					nextWordInitials += wordInitials.String()
					seg.wordEnd = len(nextWordInitials)
					segs = append(segs, seg)
				}
			}
			walk(i+1, nextFull, nextInitials, nextWordInitials, segs, secondary || !current.primary[j])
			if len(forms) >= maxForms {
				return
			}
		}
	}
	walk(0, "", "", "", nil, false)
	// 多词拉丁名称追加“前几个词的首字母 + 后面词的全文”，例如
	// Visual Studio Code 还可以用 vscode 命中。
	for _, alias := range latinAliases(text) {
		addForm(alias, alias, alias, false, nil)
	}
	return forms
}

// latinAliases 为多词拉丁名称生成混合缩写，只处理全部为 ASCII 字母/数字
// 的词，避免把中文词拼进别名。
func latinAliases(text string) []string {
	words := splitWords(text)
	if len(words) < 2 {
		return nil
	}
	for _, word := range words {
		for _, r := range word {
			if r > unicode.MaxASCII || (!unicode.IsLetter(r) && !unicode.IsDigit(r)) {
				return nil
			}
		}
	}
	aliases := make([]string, 0, len(words)-1)
	for split := 1; split < len(words); split++ {
		var builder strings.Builder
		for _, word := range words[:split] {
			builder.WriteString(firstRune(word))
		}
		for _, word := range words[split:] {
			builder.WriteString(word)
		}
		aliases = append(aliases, builder.String())
	}
	return aliases
}

// parseUnits 把文本切成汉字/词组、拉丁词和分隔符；分隔符只断开词边界。
func parseUnits(text string) []unit {
	runes := []rune(text)
	units := make([]unit, 0, len(runes))
	var latin strings.Builder
	latinStart := -1
	flushLatin := func(end int) {
		if latin.Len() == 0 {
			return
		}
		word := strings.ToLower(latin.String())
		start := latinStart
		latin.Reset()
		latinStart = -1
		units = append(units, unit{
			kind:         unitLatin,
			start:        start,
			end:          end,
			alternatives: [][]string{{word}},
			primary:      []bool{true},
		})
	}

	for i := 0; i < len(runes); {
		r := runes[i]
		if unicode.Is(unicode.Han, r) {
			flushLatin(i)
			if readings, length := lookupPhrase(runes, i); length > 0 {
				alternatives := make([][]string, 0, len(readings))
				for _, reading := range readings {
					if len(reading) > 0 {
						alternatives = append(alternatives, reading)
					}
				}
				if len(alternatives) > 0 {
					units = append(units, unit{
						kind:         unitSyllables,
						start:        i,
						end:          i + length,
						alternatives: alternatives,
						primary:      allPrimary(len(alternatives)),
					})
					i += length
					continue
				}
			}
			readings := charReadings(r)
			alternatives := make([][]string, 0, len(readings))
			primary := make([]bool, 0, len(readings))
			for j, reading := range readings {
				alternatives = append(alternatives, []string{reading})
				primary = append(primary, j == 0)
			}
			units = append(units, unit{
				kind:         unitSyllables,
				start:        i,
				end:          i + 1,
				alternatives: alternatives,
				primary:      primary,
			})
			i++
			continue
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			if latinStart < 0 {
				latinStart = i
			}
			latin.WriteRune(unicode.ToLower(r))
			i++
			continue
		}
		// 空格、标点、符号只断开拉丁词，不进入拼音形式。
		flushLatin(i)
		i++
	}
	flushLatin(len(runes))
	return units
}

// charReadings 返回一个汉字的读音，默认读音在前，其余为异读。
func charReadings(r rune) []string {
	args := pinyinArgs
	args.Heteronym = true
	args.Fallback = func(r rune, _ pinyin.Args) []string {
		return []string{string(r)}
	}
	raw := pinyin.SinglePinyin(r, args)
	readings := make([]string, 0, len(raw))
	seen := make(map[string]bool, len(raw))
	for _, reading := range raw {
		reading = normalizePinyin(reading)
		if reading == "" || seen[reading] {
			continue
		}
		seen[reading] = true
		readings = append(readings, reading)
	}
	if len(readings) == 0 {
		return []string{string(r)}
	}
	return readings
}

// pinyinArgs 是单字转换的默认参数；每次调用会复制并打开多音字。
var pinyinArgs = pinyin.NewArgs()

func allPrimary(n int) []bool {
	primary := make([]bool, n)
	for i := range primary {
		primary[i] = true
	}
	return primary
}

func firstRune(s string) string {
	if s == "" {
		return ""
	}
	_, size := utf8.DecodeRuneInString(s)
	return s[:size]
}

// normalizePinyin 去掉声调、统一小写，并把 ü 写成 v。
func normalizePinyin(s string) string {
	s = strings.ReplaceAll(s, "ü", "v")
	s = strings.ReplaceAll(s, "Ü", "V")
	return strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		return unicode.ToLower(r)
	}, s)
}

// lookupPhrase 从 start 开始查找最长短语修正，返回读音和占用的字符数。
func lookupPhrase(runes []rune, start int) ([][]string, int) {
	table := phrases()
	limit := len(runes) - start
	if limit > table.maxLength {
		limit = table.maxLength
	}
	for length := limit; length > 0; length-- {
		if readings, ok := table.readings[string(runes[start:start+length])]; ok {
			return readings, length
		}
	}
	return nil, 0
}
