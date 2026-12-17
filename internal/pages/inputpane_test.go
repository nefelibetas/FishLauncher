package pages

import (
	"testing"

	"fishlauncher/internal/launcher"

	"github.com/egoist/mygo/ui"
)

// TestEscape 覆盖 Escape 的状态：有查询先清空，显式模式退回主页，主页且
// 查询为空时退出；主页混合搜索清空后回到主页根页面。
func TestEscape(t *testing.T) {
	query := ui.NewSignal("")
	page := ui.NewSignal(launcher.PageState{Kind: launcher.PageHome})
	engine := ui.NewSignal(launcher.DefaultSearchEngineId)
	engines := ui.NewSignalFunc(launcher.BuiltinSearchEngines(), launcher.SearchEnginesEqual)
	exits := 0
	pane := NewInputPane(query, page, engine, engines, ui.NewSignal(false), ui.NewSignal(false), nil, nil, nil, nil, func() { exits++ })
	tt := ui.NewTester(func() { pane.View() }, 480, 240)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	if err := tt.Focus("搜索"); err != nil {
		t.Fatal(err)
	}

	// 主页混合搜索 + 查询非空：清空查询并回到主页根页面。
	tt.Type("abc")
	page.Set(launcher.PageState{Kind: launcher.PageHomeSearch, Section: launcher.SectionApps})
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	if got := query.Peek(); got != "" || page.Peek().Kind != launcher.PageHome || exits != 0 {
		t.Fatalf("home search with query: query=%q page=%q exits=%d", got, page.Peek().Kind, exits)
	}

	// 显式模式 + 查询非空：只清空查询，保留显式页面。
	tt.Type("abc")
	page.Set(launcher.PageState{Kind: launcher.PageFiles})
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	if got := query.Peek(); got != "" || page.Peek().Kind != launcher.PageFiles || exits != 0 {
		t.Fatalf("files with query: query=%q page=%q exits=%d", got, page.Peek().Kind, exits)
	}

	// 显式模式 + 查询为空：退回主页根页面。
	tt.Key(0, ui.KeyEscape)
	if page.Peek().Kind != launcher.PageHome || exits != 0 {
		t.Fatalf("files empty: page=%q exits=%d", page.Peek().Kind, exits)
	}

	// 主页根页面 + 查询为空：退出。
	tt.Key(0, ui.KeyEscape)
	if exits != 1 {
		t.Fatalf("home empty exits=%d", exits)
	}
}

func TestClear(t *testing.T) {
	query := ui.NewSignal("")
	page := ui.NewSignal(launcher.PageState{Kind: launcher.PageHome})
	engine := ui.NewSignal(launcher.DefaultSearchEngineId)
	engines := ui.NewSignalFunc(launcher.BuiltinSearchEngines(), launcher.SearchEnginesEqual)
	pane := NewInputPane(query, page, engine, engines, ui.NewSignal(false), ui.NewSignal(false), nil, nil, nil, nil, nil)
	tt := ui.NewTester(func() { pane.View() }, 480, 240)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	if err := tt.Focus("搜索"); err != nil {
		t.Fatal(err)
	}
	tt.Type("wx")
	tt.SetWindowHidden(true)
	pane.Clear()
	tt.SetWindowHidden(false)
	tt.Frame()
	if query.Peek() != "" || tt.TextInputState().Text != "" {
		t.Fatalf("after clear: query=%q text=%q", query.Peek(), tt.TextInputState().Text)
	}
}
