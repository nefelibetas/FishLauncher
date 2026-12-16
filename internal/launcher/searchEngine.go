package launcher

import (
	"net/url"
	"strings"

	"fishlauncher/internal/design"
	"fishlauncher/internal/icons"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SearchEngine 是一个网页搜索引擎。
type SearchEngine struct {
	// Id 是稳定标识，用来保存用户的选择；改展示名不影响它。
	Id string
	// Name 是选择器中显示的名称。
	Name string
	// URL 是搜索地址模板，"%s" 处填入 URL 编码后的关键词。
	URL string
	// Icon 是引擎图标：启动时先用通用网络图标占位，异步从引擎站点地址
	// 获取 favicon 后替换为站点图标位图。
	Icon ui.ImageSource
	// IconColor 是 SVG 占位图标的颜色；位图保留自身颜色，忽略它。
	IconColor style.Color
}

// DefaultSearchEngineId 是首次启动时选中的搜索引擎。
const DefaultSearchEngineId = "bing"

// CustomEnginePrefix 是自定义搜索引擎 Id 的前缀；它同时用于区分内置引擎
// 与落盘的自定义引擎。
const CustomEnginePrefix = "custom:"

// IsCustomEngine 报告引擎 Id 是否属于自定义搜索引擎。
func IsCustomEngine(id string) bool {
	return strings.HasPrefix(id, CustomEnginePrefix)
}

// BuiltinSearchEngines 返回内置搜索引擎。每次都返回一份新的切片，调用方
// 可以安全地追加自定义引擎。图标先用通用占位图标，启动后从各自站点地址
// 获取 favicon；不在二进制里内嵌品牌图标。
func BuiltinSearchEngines() []SearchEngine {
	return []SearchEngine{
		{Id: "bing", Name: "必应", URL: "https://www.bing.com/search?q=%s", Icon: icons.Web, IconColor: design.Accent},
		{Id: "baidu", Name: "百度", URL: "https://www.baidu.com/s?wd=%s", Icon: icons.Web, IconColor: design.Accent},
		{Id: "google", Name: "Google", URL: "https://www.google.com/search?q=%s", Icon: icons.Web, IconColor: design.Accent},
		{Id: "duckduckgo", Name: "DuckDuckGo", URL: "https://duckduckgo.com/?q=%s", Icon: icons.Web, IconColor: design.Accent},
	}
}

// FindSearchEngine 返回 id 对应的搜索引擎；找不到时回退到第一个，
// 保证选择器和后续的搜索始终有一个可用引擎。
func FindSearchEngine(engines []SearchEngine, id string) SearchEngine {
	for _, engine := range engines {
		if engine.Id == id {
			return engine
		}
	}
	if len(engines) > 0 {
		return engines[0]
	}
	return BuiltinSearchEngines()[0]
}

// SearchEnginesEqual 比较两份引擎列表，供切片信号决定是否通知界面。
func SearchEnginesEqual(a, b []SearchEngine) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Id != b[i].Id ||
			a[i].Name != b[i].Name ||
			a[i].URL != b[i].URL ||
			a[i].Icon != b[i].Icon ||
			a[i].IconColor != b[i].IconColor {
			return false
		}
	}
	return true
}

// SearchURL 把 trim 后的关键词编码后填入引擎的 URL 模板。只替换第一个
// "%s"，URL 里其他百分号编码不受影响。
func (engine SearchEngine) SearchURL(query string) string {
	return strings.Replace(engine.URL, "%s", url.QueryEscape(strings.TrimSpace(query)), 1)
}
