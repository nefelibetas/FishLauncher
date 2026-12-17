package app

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"fishlauncher/internal/design"
	"fishlauncher/internal/icons"
	"fishlauncher/internal/launcher"
	"fishlauncher/locales"
)

// storedEngine 是自定义引擎落盘的最小字段；站点图标缓存在本地缓存目录。
type storedEngine struct {
	Id   string `json:"id"`
	Name string `json:"name"`
	URL  string `json:"url"`
}

func customEnginesFile() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "FishLauncher", "search-engines.json")
}

// loadCustomEngines 读取自定义引擎，图标先用网络占位，稍后由启动流程填入
// 本地缓存或异步从站点获取。
func loadCustomEngines() []launcher.SearchEngine {
	data, err := os.ReadFile(customEnginesFile())
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			log.Print("read search engines: ", err)
		}
		return nil
	}
	var stored []storedEngine
	if err := json.Unmarshal(data, &stored); err != nil {
		log.Print("parse search engines: ", err)
		return nil
	}
	engines := make([]launcher.SearchEngine, 0, len(stored))
	for _, item := range stored {
		id := item.Id
		if id == "" {
			id = customEngineId(item.URL)
		}
		engines = append(engines, launcher.SearchEngine{
			Id:        id,
			Name:      item.Name,
			URL:       item.URL,
			Icon:      icons.Web,
			IconColor: design.Accent,
		})
	}
	return engines
}

// saveCustomEngines 只保存自定义引擎；内置引擎随二进制更新。
func saveCustomEngines(engines []launcher.SearchEngine) {
	stored := make([]storedEngine, 0, len(engines))
	for _, engine := range engines {
		if launcher.IsCustomEngine(engine.Id) {
			stored = append(stored, storedEngine{Id: engine.Id, Name: engine.Name, URL: engine.URL})
		}
	}
	data, err := json.MarshalIndent(stored, "", "\t")
	if err != nil {
		log.Print("encode search engines: ", err)
		return
	}
	path := customEnginesFile()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		log.Print("create search engines directory: ", err)
		return
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		log.Print("write search engines: ", err)
	}
}

// openAddEngine 显示添加搜索引擎表单。
func (l *FishLauncher) openAddEngine() {
	l.AddingEngine.Set(true)
}

// cancelAddEngine 关闭表单并把焦点还给搜索框。
func (l *FishLauncher) cancelAddEngine() {
	l.AddingEngine.Set(false)
	if l.inputPane != nil {
		l.inputPane.Focus()
	}
}

// buildSearchEngine 校验名称与搜索地址模板并构造自定义引擎；existing 用来
// 拒绝重复的搜索地址。
func buildSearchEngine(name, template string, existing []launcher.SearchEngine) (launcher.SearchEngine, error) {
	name = strings.TrimSpace(name)
	template = strings.TrimSpace(template)
	if name == "" {
		return launcher.SearchEngine{}, errors.New(locales.EngineNameRequired())
	}
	if !validEngineURL(template) {
		return launcher.SearchEngine{}, errors.New(locales.EngineURLInvalid())
	}
	if !strings.Contains(template, "%s") {
		return launcher.SearchEngine{}, errors.New(locales.EngineURLTemplate())
	}
	if !strings.HasPrefix(template, "http://") && !strings.HasPrefix(template, "https://") {
		return launcher.SearchEngine{}, errors.New(locales.EngineURLInvalid())
	}
	for _, engine := range existing {
		if strings.EqualFold(strings.TrimSpace(engine.URL), template) {
			return launcher.SearchEngine{}, errors.New(locales.EngineDuplicate())
		}
	}
	return launcher.SearchEngine{
		Id:        customEngineId(template),
		Name:      name,
		URL:       template,
		Icon:      icons.Web,
		IconColor: design.Accent,
	}, nil
}

// addSearchEngine 校验并追加一个自定义引擎，随后异步获取站点图标。
func (l *FishLauncher) addSearchEngine(name, template string) error {
	engines := l.Engines.Peek()
	engine, err := buildSearchEngine(name, template, engines)
	if err != nil {
		return err
	}
	next := make([]launcher.SearchEngine, 0, len(engines)+1)
	next = append(next, engines...)
	next = append(next, engine)
	l.Engines.Set(next)
	l.SearchEngine.Set(engine.Id)
	saveCustomEngines(next)
	l.AddingEngine.Set(false)
	if l.inputPane != nil {
		l.inputPane.Focus()
	}
	// 先显示网络图标占位，站点图标到达后只替换该引擎的图标。
	go l.fetchEngineIcon(engine, false)
	return nil
}

// addEngineFromSettings 在设置窗口里校验并追加自定义引擎；不改当前默认
// 引擎，用户可以在列表里点选。
func (l *FishLauncher) addEngineFromSettings(name, template string) error {
	engines := l.Engines.Peek()
	engine, err := buildSearchEngine(name, template, engines)
	if err != nil {
		return err
	}
	next := make([]launcher.SearchEngine, 0, len(engines)+1)
	next = append(next, engines...)
	next = append(next, engine)
	l.Engines.Set(next)
	saveCustomEngines(next)
	go l.fetchEngineIcon(engine, false)
	return nil
}

// deleteEngineFromSettings 删除内置或自定义引擎；内置引擎的删除记入
// settings.json，自定义引擎从 search-engines.json 移除。至少保留一个引擎，
// 如果删掉的是当前默认引擎，则回退到剩余列表的第一个并保存。
func (l *FishLauncher) deleteEngineFromSettings(id string) {
	engines := l.Engines.Peek()
	if len(engines) <= 1 {
		return
	}
	next := make([]launcher.SearchEngine, 0, len(engines))
	for _, engine := range engines {
		if engine.Id != id {
			next = append(next, engine)
		}
	}
	if len(next) == len(engines) {
		return
	}
	l.Engines.Set(next)
	if launcher.IsCustomEngine(id) {
		saveCustomEngines(next)
	} else {
		known := false
		for _, deleted := range l.settings.DeletedEngines {
			if deleted == id {
				known = true
				break
			}
		}
		if !known {
			l.settings.DeletedEngines = append(l.settings.DeletedEngines, id)
			saveSettings(l.settings)
		}
	}
	l.invalidateEngineIconFetch(id)
	removeEngineIconCache(id)
	if l.SearchEngine.Peek() == id || l.settings.SearchEngine == id {
		l.setDefaultEngine(next[0].Id)
	}
}

// hasSearchEngine 报告 engines 里是否存在 id 对应的引擎。
func hasSearchEngine(engines []launcher.SearchEngine, id string) bool {
	for _, engine := range engines {
		if engine.Id == id {
			return true
		}
	}
	return false
}

// customEngineId 由搜索地址生成稳定 ID，地址重复时 ID 也重复。
func customEngineId(template string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(template)))
	return launcher.CustomEnginePrefix + hex.EncodeToString(sum[:8])
}

func validEngineURL(template string) bool {
	parsed, err := url.Parse(strings.ReplaceAll(template, "%s", ""))
	return err == nil && parsed.Host != "" && (parsed.Scheme == "http" || parsed.Scheme == "https")
}

// refreshEngineIcons 异步获取全部引擎（内置与自定义）的站点图标。
// force 为 false 时只处理尚无本地缓存的引擎；force 为 true 时忽略缓存，
// 重新抓取全部引擎并更新设置页的刷新状态。
func (l *FishLauncher) refreshEngineIcons(force bool) {
	engines := append([]launcher.SearchEngine(nil), l.Engines.Peek()...)
	if !force {
		for _, engine := range engines {
			go l.fetchEngineIcon(engine, false)
		}
		return
	}
	if l.RefreshingIcons == nil || l.RefreshingIcons.Peek() {
		return
	}
	l.RefreshingIcons.Set(true)
	go func() {
		var wg sync.WaitGroup
		for _, engine := range engines {
			wg.Add(1)
			go func(engine launcher.SearchEngine) {
				defer wg.Done()
				l.fetchEngineIcon(engine, true)
			}(engine)
		}
		wg.Wait()
		if l.Panel != nil {
			l.Panel.Update(func() {
				l.RefreshingIcons.Set(false)
			})
		}
	}()
}

// fetchEngineIcon 在后台读取站点图标：先查本地缓存（除非强制刷新），
// 成功后写回缓存并回到主线程替换对应引擎。过期任务的结果会被丢弃。
func (l *FishLauncher) fetchEngineIcon(engine launcher.SearchEngine, force bool) {
	if !force && engine.Icon != nil && engine.Icon != icons.Web {
		// 启动时已经从缓存填入图标，不再访问网络。
		return
	}
	seq := l.beginEngineIconFetch(engine.Id)
	if !force {
		if cached, ok := loadEngineIconCache(engine.Id); ok {
			l.setEngineIconIfLatest(engine.Id, cached, seq)
			return
		}
	}
	icon, data := fetchSiteIcon(engine.URL)
	if icon == nil || len(data) == 0 {
		return
	}
	l.iconFetchMu.Lock()
	if l.iconFetchLatest[engine.Id] != seq {
		l.iconFetchMu.Unlock()
		return
	}
	if err := saveEngineIconCache(engine.Id, data); err != nil {
		log.Print("save engine icon: ", err)
	}
	l.iconFetchMu.Unlock()
	l.setEngineIconIfLatest(engine.Id, icon, seq)
}

// fetchSiteIcon 移至 favicon.go：支持 ICO 解码、首页 <link rel="icon"> 发现
// 与常见 favicon 路径回退。
