package search

import (
	"strconv"
	"testing"
)

// keys 把结果转成便于断言的 key 列表。
func keys(matches []Match[string]) []string {
	result := make([]string, len(matches))
	for i, match := range matches {
		result[i] = match.Key
	}
	return result
}

func testIndex() *Index[string] {
	return New([]Document[string]{
		{Key: "wechat", Fields: []Field{{Text: "微信", Pinyin: true}}},
		{Key: "qqmusic", Fields: []Field{{Text: "QQ音乐", Pinyin: true}}},
		{Key: "changsha", Fields: []Field{{Text: "长沙银行", Pinyin: true}}},
		{Key: "chongqing", Fields: []Field{{Text: "重庆银行", Pinyin: true}}},
		{Key: "yinhang", Fields: []Field{{Text: "银行", Pinyin: true}}},
		{Key: "music", Fields: []Field{{Text: "音乐", Pinyin: true}}},
		{Key: "xiamen", Fields: []Field{{Text: "厦门航空", Pinyin: true}}},
		{Key: "changning", Fields: []Field{{Text: "长宁区", Pinyin: true}}},
		{Key: "liuan", Fields: []Field{{Text: "六安", Pinyin: true}}},
		{Key: "chaoyang", Fields: []Field{{Text: "朝阳", Pinyin: true}}},
		{Key: "wang", Fields: []Field{{Text: "王", Pinyin: true}}},
		{Key: "yu", Fields: []Field{{Text: "余", Pinyin: true}}},
		{Key: "vscode", Fields: []Field{{Text: "Visual Studio Code", Pinyin: true}}},
		{Key: "wps", Fields: []Field{{Text: "WPS Office", Pinyin: true}}},
		{Key: "chrome", Fields: []Field{{Text: "Google Chrome", Pinyin: true}}},
	})
}

func TestSearchPinyinAndInitials(t *testing.T) {
	index := testIndex()
	cases := []struct {
		query string
		want  string
	}{
		{"weix", "wechat"},
		{"wx", "wechat"},
		{"weixin", "wechat"},
		{"WEIX", "wechat"},
		{"qqyy", "qqmusic"},
		{"qqyinyue", "qqmusic"},
		{"yinyue", "music"},
		{"changsha", "changsha"},
		{"chongqing", "chongqing"},
		{"yinhang", "yinhang"},
		{"xiamen", "xiamen"},
		{"changning", "changning"},
		{"luan", "liuan"},
		{"vsc", "vscode"},
		{"vscode", "vscode"},
		{"vs code", "vscode"},
		{"wps", "wps"},
		{"wo", "wps"},
		{"chrome", "chrome"},
	}
	for _, test := range cases {
		t.Run(test.query, func(t *testing.T) {
			matches := index.Search(test.query)
			if len(matches) == 0 || matches[0].Key != test.want {
				t.Fatalf("Search(%q) = %v, want first %q", test.query, keys(matches), test.want)
			}
		})
	}
}

func TestSearchPhraseCorrections(t *testing.T) {
	index := testIndex()
	// 长沙不能继续返回逐字默认的 zhangsha。
	if matches := index.Search("zhangsha"); len(matches) != 0 {
		t.Fatalf("zhangsha = %v, want no match", keys(matches))
	}
	// 重庆也不能继续返回 zhong qing。
	if matches := index.Search("zhongqing"); len(matches) != 0 {
		t.Fatalf("zhongqing = %v, want no match", keys(matches))
	}
	// 银行、音乐使用词组读音。
	if matches := index.Search("yinxing"); len(matches) != 0 {
		t.Fatalf("yinxing = %v, want no match", keys(matches))
	}
	// 朝阳有两个合法读音，都要能搜到。
	for _, query := range []string{"zhaoyang", "chaoyang"} {
		if matches := index.Search(query); len(matches) == 0 || matches[0].Key != "chaoyang" {
			t.Fatalf("%s = %v", query, keys(matches))
		}
	}
}

func TestSearchSecondaryReadingsRankLower(t *testing.T) {
	index := testIndex()
	matches := index.Search("yu")
	if len(matches) == 0 {
		t.Fatal("no matches")
	}
	if matches[0].Key != "yu" {
		t.Fatalf("first = %q, want primary yu match", matches[0].Key)
	}
	for _, match := range matches[1:] {
		if match.Key == "wang" && match.Score <= matches[0].Score {
			t.Fatalf("secondary 王 ranked at %d, primary yu at %d", match.Score, matches[0].Score)
		}
	}
}

func TestSearchSecondaryReadingsAreNotContained(t *testing.T) {
	index := New([]Document[string]{
		{Key: "wechat", Fields: []Field{{Text: "微信", Pinyin: true}}},
		{Key: "camera", Fields: []Field{{Text: "相机", Pinyin: true}}},
		{Key: "phone", Fields: []Field{{Text: "手机连接", Pinyin: true}}},
	})
	if got := keys(index.Search("we")); len(got) != 1 || got[0] != "wechat" {
		t.Fatalf("we = %v, want only wechat", got)
	}
}

func TestSearchFieldWeightsAndDirectFields(t *testing.T) {
	index := New([]Document[string]{
		{Key: "name", Fields: []Field{{Text: "微信", Pinyin: true}}},
		{Key: "path", Fields: []Field{
			{Text: "报告.pdf"},
			{Text: `D:\微信\报告.pdf`, Weight: 4},
		}},
		{Key: "body", Fields: []Field{
			{Text: "会议记录"},
			{Text: "明天下午三点开会", Weight: 4},
		}},
	})
	if matches := index.Search("微信"); len(matches) < 2 || matches[0].Key != "name" {
		t.Fatalf("weighted search = %v, want name first", keys(matches))
	}
	// 路径字段没有开拼音，weixin 不应命中路径。
	if matches := index.Search("weixin"); len(matches) != 1 || matches[0].Key != "name" {
		t.Fatalf("pinyin path = %v, want only name", keys(matches))
	}
	if matches := index.Search("开会"); len(matches) == 0 || matches[0].Key != "body" {
		t.Fatalf("body direct = %v", keys(matches))
	}
}

func TestSearchEmptyAndStableOrder(t *testing.T) {
	index := testIndex()
	if got := index.Search(""); got != nil {
		t.Fatalf("empty query = %v", keys(got))
	}
	if got := index.Search("  "); got != nil {
		t.Fatalf("blank query = %v", keys(got))
	}
	// 同层级保持文档顺序：两个包含 "o" 的应用按输入顺序。
	if got := index.Search("o"); len(got) < 2 || got[0].Key != "vscode" {
		t.Fatalf("stable order = %v", keys(got))
	}
}

func TestSearchLiteralFallbacks(t *testing.T) {
	index := New([]Document[string]{
		{Key: "calculator", Fields: []Field{{Text: "Calculator"}}},
		{Key: "calendar", Fields: []Field{{Text: "Calendar"}}},
	})
	for _, query := range []string{"calc", "CALC", "calculator"} {
		matches := index.Search(query)
		if len(matches) == 0 || matches[0].Key != "calculator" {
			t.Fatalf("%s = %v", query, keys(matches))
		}
	}
}

func benchmarkDocs() []Document[string] {
	names := []string{"微信", "QQ音乐", "长沙银行", "重庆银行", "Visual Studio Code", "WPS Office", "网易云音乐", "支付宝"}
	docs := make([]Document[string], 5000)
	for i := range docs {
		docs[i] = Document[string]{
			Key:    strconv.Itoa(i),
			Fields: []Field{{Text: names[i%len(names)] + " " + strconv.Itoa(i), Pinyin: true}},
		}
	}
	return docs
}

func BenchmarkSearch5000(b *testing.B) {
	index := New(benchmarkDocs())
	b.ResetTimer()
	for b.Loop() {
		index.Search("weix")
	}
}

func BenchmarkIndex5000(b *testing.B) {
	docs := benchmarkDocs()
	b.ResetTimer()
	for b.Loop() {
		New(docs)
	}
}
