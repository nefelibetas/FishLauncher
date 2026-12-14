package launcher

import "testing"

func TestSearchURL(t *testing.T) {
	engine := FindSearchEngine(BuiltinSearchEngines(), "bing")
	got := engine.SearchURL(" 微信 & Go ")
	want := "https://www.bing.com/search?q=%E5%BE%AE%E4%BF%A1+%26+Go"
	if got != want {
		t.Fatalf("SearchURL = %q, want %q", got, want)
	}
}
