package bookmarks

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Store 是书签的内存列表和 JSON 持久化文件。地址是书签唯一键：重复固定
// 同一个地址时只更新名称，不新增条目。
type Store struct {
	mu    sync.Mutex
	path  string
	items []Bookmark
}

// Open 读取书签文件；文件不存在或内容损坏时返回空列表，不阻止启动。
func Open(path string) *Store {
	store := &Store{path: path}
	data, err := os.ReadFile(path)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			// 读取失败时仍保留空存储，下一次保存会重新建立文件。
			return store
		}
		return store
	}
	var items []Bookmark
	if err := json.Unmarshal(data, &items); err != nil {
		return store
	}
	store.items = items
	return store
}

// All 返回书签列表的副本，按添加顺序排列。
func (store *Store) All() []Bookmark {
	store.mu.Lock()
	defer store.mu.Unlock()
	items := make([]Bookmark, len(store.items))
	copy(items, store.items)
	return items
}

// Find 按 ID 查找书签。
func (store *Store) Find(id string) (Bookmark, bool) {
	store.mu.Lock()
	defer store.mu.Unlock()
	for _, item := range store.items {
		if item.ID == id {
			return item, true
		}
	}
	return Bookmark{}, false
}

// Add 添加或更新同名地址的书签并立即落盘。added 表示是否新增了条目。
func (store *Store) Add(name, address, iconKey string) (Bookmark, bool, error) {
	name = strings.TrimSpace(name)
	address = strings.TrimSpace(address)
	if name == "" || address == "" {
		return Bookmark{}, false, errors.New("bookmark name and address are required")
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	for i := range store.items {
		if strings.EqualFold(strings.TrimSpace(store.items[i].Address), address) {
			if store.items[i].Name != name || store.items[i].IconKey != iconKey {
				store.items[i].Name = name
				store.items[i].IconKey = iconKey
				if err := store.saveLocked(); err != nil {
					return Bookmark{}, false, err
				}
			}
			return store.items[i], false, nil
		}
	}
	item := Bookmark{
		ID:      bookmarkID(address),
		Name:    name,
		Address: address,
		IconKey: iconKey,
	}
	store.items = append(store.items, item)
	if err := store.saveLocked(); err != nil {
		store.items = store.items[:len(store.items)-1]
		return Bookmark{}, false, err
	}
	return item, true, nil
}

// Move 把书签相对当前位置移动 delta 格（-1 上移、+1 下移），并落盘。
// 越界（例如最后一个书签继续下移）时不改变顺序。
func (store *Store) Move(id string, delta int) (bool, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	from := -1
	for i := range store.items {
		if store.items[i].ID == id {
			from = i
			break
		}
	}
	if from < 0 {
		return false, nil
	}
	to := from + delta
	if to < 0 || to >= len(store.items) || to == from {
		return false, nil
	}
	store.items[from], store.items[to] = store.items[to], store.items[from]
	if err := store.saveLocked(); err != nil {
		store.items[from], store.items[to] = store.items[to], store.items[from]
		return false, err
	}
	return true, nil
}

// Remove 删除指定书签并立即落盘。
func (store *Store) Remove(id string) (bool, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	index := -1
	for i := range store.items {
		if store.items[i].ID == id {
			index = i
			break
		}
	}
	if index < 0 {
		return false, nil
	}
	removed := store.items[index]
	store.items = append(store.items[:index], store.items[index+1:]...)
	if err := store.saveLocked(); err != nil {
		store.items = append(store.items[:index], append([]Bookmark{removed}, store.items[index:]...)...)
		return false, err
	}
	return true, nil
}

// bookmarkID 由地址生成稳定 ID，同一目标重复固定时得到相同标识。
func bookmarkID(address string) string {
	sum := sha256.Sum256([]byte(strings.ToLower(strings.TrimSpace(address))))
	return hex.EncodeToString(sum[:8])
}

// saveLocked 在持锁状态下写入 JSON 文件。
func (store *Store) saveLocked() error {
	if store.path == "" {
		return nil
	}
	data, err := json.MarshalIndent(store.items, "", "\t")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(store.path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(store.path, data, 0o644)
}
