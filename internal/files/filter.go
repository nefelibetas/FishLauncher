package files

import "strings"

// FlagDirectory 是 RawEntry.Flags 和 Entry.EntryFlags 中的目录标志，
// 与 native ntfs.Entry.Flags bit 0 保持一致。
const FlagDirectory uint16 = 1

// excludedDirNames 是不进入文件索引的目录名（忽略大小写）。
// 既有系统目录，也有常见的开发缓存目录，避免它们稀释结果。
var excludedDirNames = map[string]struct{}{
	"$extend":                   {},
	"$recycle.bin":              {},
	"$winreagent":               {},
	"$windows.~bt":              {},
	"$windows.~ws":              {},
	".git":                      {},
	".venv":                     {},
	"__pycache__":               {},
	"appdata":                   {},
	"config.msi":                {},
	"documents and settings":    {},
	"msocache":                  {},
	"node_modules":              {},
	"onedrivetemp":              {},
	"perflogs":                  {},
	"program files":             {},
	"program files (x86)":       {},
	"programdata":               {},
	"recovery":                  {},
	"system volume information": {},
	"target":                    {},
	"venv":                      {},
	"windows":                   {},
}

// FilterExcluded 删除被排除目录及其全部后代条目。
// 目录关系通过 MFT 记录号连接；父目录不在列表中的条目按顶层处理。
func FilterExcluded(raw []RawEntry) []RawEntry {
	if len(raw) == 0 {
		return raw
	}
	dirIndex := make(map[uint32]int, len(raw)/8)
	for i := range raw {
		if raw[i].Flags&FlagDirectory != 0 {
			dirIndex[raw[i].Record] = i
		}
	}
	memo := make(map[uint32]bool, len(dirIndex))
	visiting := make(map[uint32]bool, 32)
	var excludedDir func(record uint32) bool
	excludedDir = func(record uint32) bool {
		if record == RootRecord {
			return false
		}
		if excluded, ok := memo[record]; ok {
			return excluded
		}
		if visiting[record] {
			return false
		}
		idx, ok := dirIndex[record]
		if !ok {
			return false
		}
		visiting[record] = true
		excluded := false
		if _, skip := excludedDirNames[strings.ToLower(raw[idx].Name)]; skip {
			excluded = true
		} else {
			excluded = excludedDir(raw[idx].Parent)
		}
		delete(visiting, record)
		memo[record] = excluded
		return excluded
	}

	filtered := make([]RawEntry, 0, len(raw))
	for i := range raw {
		entry := raw[i]
		// 根目录下的 $MFT、$Extend 等是 NTFS 元数据，不是用户文件。
		if entry.Parent == RootRecord && strings.HasPrefix(entry.Name, "$") {
			continue
		}
		if entry.Flags&FlagDirectory != 0 {
			if excludedDir(entry.Record) {
				continue
			}
		} else if excludedDir(entry.Parent) {
			continue
		}
		filtered = append(filtered, entry)
	}
	return filtered
}
