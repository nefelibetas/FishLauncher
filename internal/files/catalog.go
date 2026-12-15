package files

import (
	"context"
	"errors"
	"iter"
	"log"
	"sort"
	"strings"
	"sync"
	"time"

	"fishlauncher/internal/modules/ntfs"

	"github.com/egoist/mygo/ui"
)

const (
	// PageSize 是文件搜索每次加载的条目数。
	PageSize = 300
	// MaxResults 保留为第一次搜索的默认上限。
	MaxResults = PageSize
	// ErrorAccessDenied 表示读取 MFT 需要管理员权限。
	ErrorAccessDenied = "access_denied"
	// ErrorFailed 表示卷枚举或扫描失败。
	ErrorFailed = "failed"
)

const (
	journalPollInterval = time.Second
	// maxDeltaChanges 超过后触发一次全量重建，避免 USN 覆盖层无限增长。
	maxDeltaChanges = 50_000
)

type scanner interface {
	Volumes() ([]ntfs.Volume, error)
	Scan(ctx context.Context, volumeID string) iter.Seq2[[]ntfs.Entry, error]
	Journal(volumeID string) (ntfs.Journal, error)
	Changes(ctx context.Context, volumeID string, since int64) (ntfs.UsnBatch, error)
}

// volumeState 是单个卷的基础索引和 USN 增量覆盖层。
type volumeState struct {
	id    string
	root  string
	base  *Index
	delta map[uint32]RawEntry

	// deleted 标记基础索引中已被修改/删除的记录对应的引用。
	deleted    map[Ref]struct{}
	deltaIndex *Index

	journalID     int64
	checkpoint    int64
	journalActive bool
}

// Result 是文件搜索的一条结果。
type Result struct {
	Name   string
	Path   string
	Size   int64
	MTime  time.Time
	IsDir  bool
	Ref    Ref
	Volume string
}

// Catalog 异步扫描 NTFS 卷，并在运行期间用 USN Journal 维护增量。
type Catalog struct {
	// Loading 表示正在枚举卷和读取 MFT。
	Loading *ui.Signal[bool]
	// Error 是 ErrorAccessDenied、ErrorFailed 或空字符串。
	Error *ui.Signal[string]
	// Version 在索引发布、USN 更新或失败后递增，驱动搜索结果重建。
	Version *ui.Signal[int]

	post    func(func())
	scanner scanner
	volumes []volumeIndex
}

// NewCatalog 创建文件目录。post 必须把函数投递回主线程。
func NewCatalog(post func(func())) *Catalog {
	if post == nil {
		post = func(fn func()) { fn() }
	}
	return &Catalog{
		Loading: ui.NewSignal(false),
		Error:   ui.NewSignal(""),
		Version: ui.NewSignal(0),
		post:    post,
	}
}

// Load 异步枚举所有 NTFS 卷、扫描 MFT 并构建索引。
func (catalog *Catalog) Load() {
	if catalog.Loading.Peek() {
		return
	}
	catalog.Loading.Set(true)
	catalog.Error.Set("")
	go func() {
		built, err := catalog.scanAll()
		key := ""
		if err != nil {
			log.Print("load file index: ", err)
			key = ErrorFailed
			if errors.Is(err, ntfs.ErrAccessDenied) {
				key = ErrorAccessDenied
			}
		}
		catalog.post(func() {
			if err == nil {
				catalog.mu.Lock()
				catalog.volumes = built
				catalog.mu.Unlock()
				catalog.Version.Set(catalog.Version.Peek() + 1)
				catalog.watchOnce.Do(func() { go catalog.watch() })
			}
			catalog.Error.Set(key)
			catalog.Loading.Set(false)
		})
	}()
}

func (catalog *Catalog) ensureScanner() (scanner, error) {
	catalog.mu.Lock()
	defer catalog.mu.Unlock()
	if catalog.scanner != nil {
		return catalog.scanner, nil
	}
	source, err := ntfs.NewScanner()
	if err != nil {
		return nil, err
	}
	catalog.scanner = source
	return source, nil
}

func (catalog *Catalog) scanAll() ([]*volumeState, error) {
	source, err := catalog.ensureScanner()
	if err != nil {
		return nil, err
	}
	volumes, err := source.Volumes()
	if err != nil {
		return nil, err
	}
	built := make([]*volumeState, 0, len(volumes))
	for _, volume := range volumes {
		if volume.MountPoint == "" {
			continue
		}
		// 在扫描 MFT 前记录 checkpoint，扫描期间发生的变更由 USN 回放补上。
		journal, journalErr := source.Journal(volume.ID)
		journalActive := journalErr == nil
		if journalErr != nil && !errors.Is(journalErr, ntfs.ErrJournalNotActive) {
			log.Printf("file journal %s: %v", volume.ID, journalErr)
		}
		raw, err := scanVolume(source, volume.ID)
		if err != nil {
			return nil, err
		}
		raw = FilterExcluded(raw)
		built = append(built, volumeIndex{
			id:    volume.ID,
			root:  volume.MountPoint,
			index: Build(raw),
		})
	}
	return built, nil
}

func scanVolume(source scanner, volumeID string) ([]RawEntry, error) {
	var raw []RawEntry
	for batch, err := range source.Scan(context.Background(), volumeID) {
		if err != nil {
			return nil, err
		}
		for _, entry := range batch {
			raw = append(raw, RawEntry{
				Name:   entry.Name,
				Parent: entry.Parent,
				Record: entry.Record,
				Size:   entry.Size,
				MTime:  entry.MTime,
				Flags:  entry.Flags,
			})
		}
	}
	return raw, nil
}

// Search 按文件名前缀优先、包含其次的顺序返回最多 MaxResults 条结果。
func (catalog *Catalog) Search(query string) []Result {
	results, _ := catalog.SearchLimit(query, MaxResults)
	return results
}

// SearchLimit 返回最多 limit 条结果，并报告是否还有更多匹配。
// 每次调用都按当前 limit 重新扫描；页面通过提高 limit 追加。
func (catalog *Catalog) SearchLimit(query string, limit int) ([]Result, bool) {
	query = strings.TrimSpace(query)
	if query == "" || limit <= 0 {
		return nil, false
	}
	catalog.mu.RLock()
	defer catalog.mu.RUnlock()
	if len(catalog.volumes) == 0 {
		return nil, false
	}
	results := make([]Result, 0, min(limit, 64))
	hasMore := false
	for index, volume := range catalog.volumes {
		remaining := limit - len(results)
		if remaining <= 0 {
			break
		}
		hits, more := volume.search(query, remaining+1)
		if more || len(hits) > remaining {
			hasMore = true
		}
		if len(hits) > remaining {
			hits = hits[:remaining]
		}
		results = append(results, hits...)
		if len(results) >= limit {
			if !hasMore {
				for _, rest := range catalog.volumes[index+1:] {
					if hits, more := rest.search(query, 1); more || len(hits) > 0 {
						hasMore = true
						break
					}
				}
			}
			break
		}
	}
	return results, hasMore
}
