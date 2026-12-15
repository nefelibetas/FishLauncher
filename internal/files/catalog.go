package files

import (
	"context"
	"errors"
	"iter"
	"log"
	"strings"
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

type scanner interface {
	Volumes() ([]ntfs.Volume, error)
	Scan(ctx context.Context, volumeID string) iter.Seq2[[]ntfs.Entry, error]
}

type volumeIndex struct {
	id    string
	root  string
	index *Index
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

// Catalog 异步扫描 NTFS 卷并持有一份只读文件索引。
type Catalog struct {
	// Loading 表示正在枚举卷和读取 MFT。
	Loading *ui.Signal[bool]
	// Error 是 ErrorAccessDenied、ErrorFailed 或空字符串。
	Error *ui.Signal[string]
	// Version 在索引发布或失败后递增，驱动搜索结果重建。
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
				catalog.volumes = built
				catalog.Version.Set(catalog.Version.Peek() + 1)
			}
			catalog.Error.Set(key)
			catalog.Loading.Set(false)
		})
	}()
}

func (catalog *Catalog) scanAll() ([]volumeIndex, error) {
	source := catalog.scanner
	if source == nil {
		var err error
		source, err = ntfs.NewScanner()
		if err != nil {
			return nil, err
		}
	}
	volumes, err := source.Volumes()
	if err != nil {
		return nil, err
	}
	built := make([]volumeIndex, 0, len(volumes))
	for _, volume := range volumes {
		if volume.MountPoint == "" {
			continue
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
	if query == "" || len(catalog.volumes) == 0 || limit <= 0 {
		return nil, false
	}
	results := make([]Result, 0, min(limit, 64))
	hasMore := false
	for volumeIndex, volume := range catalog.volumes {
		remaining := limit - len(results)
		if remaining <= 0 {
			break
		}
		// 多取一条用于判断当前卷是否还有更多结果。
		refs := volume.index.SearchLimit(query, remaining+1)
		if len(refs) > remaining {
			hasMore = true
			refs = refs[:remaining]
		}
		for _, ref := range refs {
			entry, ok := volume.index.EntryAt(ref)
			if !ok {
				continue
			}
			path, ok := volume.index.PathOf(ref, volume.root)
			if !ok {
				continue
			}
			base, ok := volume.index.BaseAt(ref)
			if !ok {
				continue
			}
			name := string(volume.index.NameBytes(entry.NameID))
			if name == "" {
				continue
			}
			isDir := entry.EntryFlags()&FlagDirectory != 0
			size := int64(base.Size)
			if isDir {
				size = -1
			}
			results = append(results, Result{
				Name:   name,
				Path:   path,
				Size:   size,
				MTime:  time.Unix(int64(base.MTime), 0),
				IsDir:  isDir,
				Ref:    ref,
				Volume: volume.id,
			})
		}
		if len(results) >= limit {
			if !hasMore {
				for _, rest := range catalog.volumes[volumeIndex+1:] {
					if len(rest.index.SearchLimit(query, 1)) > 0 {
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
