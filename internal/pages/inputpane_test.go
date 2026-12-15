package pages

import (
	"testing"

	"fishlauncher/internal/launcher"

	"github.com/egoist/mygo/ui"
)

// TestEscape 覆盖 Escape 的四种状态：有查询先清空，非默认模式退回默认
// 模式，默认模式且为空时退出。
func TestEscape(t *testing.T) {
	query := ui.NewSignal("")
	mode := ui.NewSignal(launcher.DefaultMode)
	engine := ui.NewSignal(launcher.DefaultSearchEngineId)
	engines := ui.NewSignalFunc(launcher.BuiltinSearchEngines(), launcher.SearchEnginesEqual)
	exits := 0
	pane := NewInputPane(query, mode, engine, engines, ui.NewSignal(false), ui.NewSignal(false), nil, nil, nil, nil, func() { exits++ })
	tt := ui.NewTester(func() { pane.View() }, 480, 240)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	if err := tt.Focus("搜索"); err != nil {
		t.Fatal(err)
	}

	// 默认模式 + 查询非空：只清空查询。
	tt.Type("abc")
	tt.Key(0, ui.KeyEscape)
	if got := query.Peek(); got != "" || mode.Peek() != launcher.DefaultMode || exits != 0 {
		t.Fatalf("default with query: query=%q mode=%q exits=%d", got, mode.Peek(), exits)
	}

	// 其他模式 + 查询非空：清空查询，保留模式。
	tt.Type("abc")
	mode.Set(launcher.ModeFiles)
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	if got := query.Peek(); got != "" || mode.Peek() != launcher.ModeFiles || exits != 0 {
		t.Fatalf("files with query: query=%q mode=%q exits=%d", got, mode.Peek(), exits)
	}

	// 其他模式 + 查询为空：退回默认模式。
	tt.Key(0, ui.KeyEscape)
	if mode.Peek() != launcher.DefaultMode || exits != 0 {
		t.Fatalf("files empty: mode=%q exits=%d", mode.Peek(), exits)
	}

	// 默认模式 + 查询为空：退出。
	tt.Key(0, ui.KeyEscape)
	if exits != 1 {
		t.Fatalf("default empty exits=%d", exits)
	}
}

func TestClear(t *testing.T) {
	query := ui.NewSignal("")
	mode := ui.NewSignal(launcher.DefaultMode)
	engine := ui.NewSignal(launcher.DefaultSearchEngineId)
	engines := ui.NewSignalFunc(launcher.BuiltinSearchEngines(), launcher.SearchEnginesEqual)
	pane := NewInputPane(query, mode, engine, engines, ui.NewSignal(false), ui.NewSignal(false), nil, nil, nil, nil, nil)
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
