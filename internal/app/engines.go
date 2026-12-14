package app

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"fishlauncher/internal/design"
	"fishlauncher/internal/icons"
	"fishlauncher/internal/launcher"
	"fishlauncher/locales"

	"github.com/egoist/mygo/ui"
)

const customEnginePrefix = "custom:"

// storedEngine 是自定义引擎落盘的最小字段；站点图标每次启动重新获取。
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

// loadCustomEngines 读取自定义引擎，图标先用网络图标占位，之后异步替换。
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
		if strings.HasPrefix(engine.Id, customEnginePrefix) {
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

// addSearchEngine 校验并追加一个自定义引擎，随后异步获取站点图标。
func (l *FishLauncher) addSearchEngine(name, template string) error {
	name = strings.TrimSpace(name)
	template = strings.TrimSpace(template)
	if name == "" {
		return errors.New(locales.EngineNameRequired())
	}
	if !validEngineURL(template) {
		return errors.New(locales.EngineURLInvalid())
	}
	if !strings.Contains(template, "%s") {
		return errors.New(locales.EngineURLTemplate())
	}
	if !strings.HasPrefix(template, "http://") && !strings.HasPrefix(template, "https://") {
		return errors.New(locales.EngineURLInvalid())
	}
	engines := l.Engines.Peek()
	for _, engine := range engines {
		if strings.EqualFold(strings.TrimSpace(engine.URL), template) {
			return errors.New(locales.EngineDuplicate())
		}
	}
	engine := launcher.SearchEngine{
		Id:        customEngineId(template),
		Name:      name,
		URL:       template,
		Icon:      icons.Web,
		IconColor: design.Accent,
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
	go l.fetchEngineIcon(engine)
	return nil
}

// customEngineId 由搜索地址生成稳定 ID，地址重复时 ID 也重复。
func customEngineId(template string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(template)))
	return customEnginePrefix + hex.EncodeToString(sum[:8])
}

func validEngineURL(template string) bool {
	parsed, err := url.Parse(strings.ReplaceAll(template, "%s", ""))
	return err == nil && parsed.Host != "" && (parsed.Scheme == "http" || parsed.Scheme == "https")
}

// refreshCustomEngineIcons 为自定义引擎重新获取站点图标；已保存的引擎在
// 每次启动后都会刷新一次。
func (l *FishLauncher) refreshCustomEngineIcons() {
	for _, engine := range l.Engines.Peek() {
		if strings.HasPrefix(engine.Id, customEnginePrefix) {
			go l.fetchEngineIcon(engine)
		}
	}
}

// fetchEngineIcon 在后台读取站点图标，成功后回到主线程替换对应引擎。
func (l *FishLauncher) fetchEngineIcon(engine launcher.SearchEngine) {
	icon := fetchSiteIcon(engine.URL)
	if icon == nil {
		return
	}
	if l.Panel == nil {
		return
	}
	l.Panel.Update(func() {
		engines := l.Engines.Peek()
		next := make([]launcher.SearchEngine, len(engines))
		copy(next, engines)
		for i := range next {
			if next[i].Id == engine.Id {
				next[i].Icon = icon
				l.Engines.Set(next)
				return
			}
		}
	})
}

// fetchSiteIcon 依次尝试站点根目录常见的 favicon 文件。只接受可解码的
// PNG/JPEG/GIF/WebP 等；ICO 解不出来时返回 nil，由调用方保留网络图标。
func fetchSiteIcon(template string) ui.ImageSource {
	parsed, err := url.Parse(strings.ReplaceAll(template, "%s", ""))
	if err != nil || parsed.Host == "" {
		return nil
	}
	scheme := parsed.Scheme
	if scheme == "" {
		scheme = "https"
	}
	base := scheme + "://" + parsed.Host
	candidates := []string{
		base + "/favicon.ico",
		base + "/favicon.png",
		base + "/apple-touch-icon.png",
	}
	client := &http.Client{Timeout: 5 * time.Second}
	for _, candidate := range candidates {
		request, err := http.NewRequest(http.MethodGet, candidate, nil)
		if err != nil {
			continue
		}
		request.Header.Set("User-Agent", "Mozilla/5.0 FishLauncher")
		response, err := client.Do(request)
		if err != nil {
			continue
		}
		data, readErr := io.ReadAll(io.LimitReader(response.Body, 1<<20))
		response.Body.Close()
		if readErr != nil || response.StatusCode/100 != 2 {
			continue
		}
		if icon, err := ui.DecodeImage(data); err == nil {
			return icon
		}
	}
	return nil
}
