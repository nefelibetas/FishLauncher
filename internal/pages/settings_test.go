package pages

import (
	"slices"
	"testing"

	"fishlauncher/internal/launcher"

	"github.com/egoist/mygo/ui"
)

func TestSettingsHomeLayoutAndRefreshIcons(t *testing.T) {
	layout := ui.NewSignal(launcher.HomeLayoutList)
	refreshing := ui.NewSignal(false)
	var layouts []launcher.HomeLayout
	refreshCalls := 0
	pane := NewSettingsPane(SettingsOptions{
		HomeLayout:      layout,
		RefreshingIcons: refreshing,
		SetHomeLayout: func(next launcher.HomeLayout) {
			layouts = append(layouts, next)
			layout.Set(next)
		},
		RefreshEngineIcons: func() {
			refreshCalls++
		},
	})
	tt := ui.NewTester(func() { pane.View() }, 720, 1200)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	if err := tt.Click("网格"); err != nil {
		t.Fatalf("click 网格: %v", err)
	}
	if got := layout.Peek(); got != launcher.HomeLayoutGrid {
		t.Fatalf("layout after clicking 网格 = %q", got)
	}
	if err := tt.Click("列表"); err != nil {
		t.Fatalf("click 列表: %v", err)
	}
	if got := layout.Peek(); got != launcher.HomeLayoutList {
		t.Fatalf("layout after clicking 列表 = %q", got)
	}
	if !slices.Equal(layouts, []launcher.HomeLayout{launcher.HomeLayoutGrid, launcher.HomeLayoutList}) {
		t.Fatalf("layout callbacks = %v", layouts)
	}

	if err := tt.Click("刷新图标"); err != nil {
		t.Fatalf("click 刷新图标: %v", err)
	}
	if refreshCalls != 1 {
		t.Fatalf("refresh calls = %d", refreshCalls)
	}

	refreshing.Set(true)
	tt.Frame()
	if !tt.HasText("正在刷新图标…") {
		t.Fatalf("refreshing state missing: %v", tt.Texts())
	}
}
