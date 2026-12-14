package launcher

import (
	"fmt"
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
	// Icon 是引擎图标，按 IconColor 上色。
	Icon *ui.SVG
	// IconColor 是图标颜色，使用固定品牌色。
	IconColor style.Color
}

// DefaultSearchEngineId 是首次启动时选中的搜索引擎。
const DefaultSearchEngineId = "bing"

// SearchEngines 是内置的搜索引擎列表，暂时是死数据。每项带选择器要用的
// 图标与品牌色；URL 模板由调用方填入编码后的关键词。
var SearchEngines = []SearchEngine{
	{Id: "bing", Name: "必应", URL: "https://www.bing.com/search?q=%s", Icon: icons.Bing, IconColor: design.BrandBing},
	{Id: "baidu", Name: "百度", URL: "https://www.baidu.com/s?wd=%s", Icon: icons.Baidu, IconColor: design.BrandBaidu},
	{Id: "google", Name: "Google", URL: "https://www.google.com/search?q=%s", Icon: icons.Google, IconColor: design.BrandGoogle},
	{Id: "duckduckgo", Name: "DuckDuckGo", URL: "https://duckduckgo.com/?q=%s", Icon: icons.DuckDuckGo, IconColor: design.BrandDuckDuckGo},
}

// SearchEngineByID 返回 id 对应的搜索引擎；找不到时回退到第一个，
// 保证选择器和后续的搜索始终有一个可用引擎。
func SearchEngineByID(id string) SearchEngine {
	for _, engine := range SearchEngines {
		if engine.Id == id {
			return engine
		}
	}
	return SearchEngines[0]
}

// SearchURL 把 trim 后的关键词编码后填入引擎的 URL 模板。
func (engine SearchEngine) SearchURL(query string) string {
	return fmt.Sprintf(engine.URL, url.QueryEscape(strings.TrimSpace(query)))
}
