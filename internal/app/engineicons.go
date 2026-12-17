package app

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"

	"fishlauncher/internal/launcher"

	"github.com/egoist/mygo/ui"
)

// engineIconsDir 返回搜索引擎图标的持久缓存目录；使用系统缓存目录，不随
// 配置漫游同步，也不影响书签/引擎配置。
func engineIconsDir() string {
	dir, err := os.UserCacheDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "FishLauncher", "icons")
}

// engineIconCachePath 由引擎 Id 的 SHA-256 生成缓存文件名。自定义引擎 Id
// 含冒号等 Windows 文件名非法字符，不能直接作为文件名。
func engineIconCachePath(id string) string {
	sum := sha256.Sum256([]byte(id))
	return filepath.Join(engineIconsDir(), hex.EncodeToString(sum[:])+".icon")
}

// loadEngineIconCache 读取并解码缓存图标；缺失或损坏时返回 false。
func loadEngineIconCache(id string) (ui.ImageSource, bool) {
	data, err := os.ReadFile(engineIconCachePath(id))
	if err != nil {
		return nil, false
	}
	icon, err := decodeIconBytes(data)
	if err != nil {
		return nil, false
	}
	return icon, true
}

// saveEngineIconCache 把已解码成功的原始图标字节写入缓存目录。
func saveEngineIconCache(id string, data []byte) error {
	path := engineIconCachePath(id)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// removeEngineIconCache 删除指定引擎的缓存图标。
func removeEngineIconCache(id string) {
	_ = os.Remove(engineIconCachePath(id))
}

// beginEngineIconFetch 为引擎开始一次图标抓取并返回序号；同一引擎的新
// 任务会让旧任务的结果失效。
func (l *FishLauncher) beginEngineIconFetch(id string) uint64 {
	l.iconFetchMu.Lock()
	defer l.iconFetchMu.Unlock()
	l.iconFetchSeq++
	if l.iconFetchLatest == nil {
		l.iconFetchLatest = make(map[string]uint64)
	}
	l.iconFetchLatest[id] = l.iconFetchSeq
	return l.iconFetchSeq
}

// isLatestEngineIconFetch 报告序号 seq 是否仍是该引擎最新的抓取任务。
func (l *FishLauncher) isLatestEngineIconFetch(id string, seq uint64) bool {
	l.iconFetchMu.Lock()
	defer l.iconFetchMu.Unlock()
	return l.iconFetchLatest[id] == seq
}

// invalidateEngineIconFetch 让该引擎所有在途抓取结果失效，用于删除引擎。
func (l *FishLauncher) invalidateEngineIconFetch(id string) {
	l.iconFetchMu.Lock()
	defer l.iconFetchMu.Unlock()
	delete(l.iconFetchLatest, id)
}

// setEngineIconIfLatest 在后台抓取完成后回到主线程替换对应引擎图标；
// 若期间已有更新的一次抓取（例如手动刷新），丢弃这次结果。
func (l *FishLauncher) setEngineIconIfLatest(id string, icon ui.ImageSource, seq uint64) {
	if l.Panel == nil {
		return
	}
	l.Panel.Update(func() {
		if !l.isLatestEngineIconFetch(id, seq) {
			return
		}
		engines := l.Engines.Peek()
		next := make([]launcher.SearchEngine, len(engines))
		copy(next, engines)
		for i := range next {
			if next[i].Id == id {
				next[i].Icon = icon
				l.Engines.Set(next)
				return
			}
		}
	})
}
