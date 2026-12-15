package files

import "strings"

// FlagDirectory 是 RawEntry.Flags 和 Entry.EntryFlags 中的目录标志，
// 与 native ntfs.Entry.Flags bit 0 保持一致。
const FlagDirectory uint16 = 1

// FilterOptions 控制可选的目录排除规则；零值表示不启用任何可选规则。
// NTFS 元数据与 Windows 更新残留目录始终排除，不受这里影响。
type FilterOptions struct {
	// ExcludeSystemDirs 跳过 Windows、Program Files、ProgramData、AppData
	// 等系统目录。
	ExcludeSystemDirs bool `json:"excludeSystemDirs"`
	// ExcludeDevCaches 跳过 .git、node_modules、target、venv 等开发缓存目录。
	ExcludeDevCaches bool `json:"excludeDevCaches"`
}

func (options FilterOptions) mask() uint32 {
	var mask uint32
	if options.ExcludeSystemDirs {
		mask |= 1 << 0
	}
	if options.ExcludeDevCaches {
		mask |= 1 << 1
	}
	return mask
}

// alwaysExcludedDirNames 是 NTFS 元数据与 Windows 更新残留目录（忽略大小写），
// 无论用户选项如何都不进入索引。
var alwaysExcludedDirNames = map[string]struct{}{
	"$extend":      {},
	"$recycle.bin": {},
	"$winreagent":  {},
	"$windows.~bt": {},
	"$windows.~ws": {},
}

// systemExcludedDirNames 是可选的 Windows / 系统目录规则。
var systemExcludedDirNames = map[string]struct{}{
	"windows":                   {},
	"program files":             {},
	"program files (x86)":       {},
	"programdata":               {},
	"appdata":                   {},
	"system volume information": {},
	"recovery":                  {},
	"perflogs":                  {},
	"msocache":                  {},
	"config.msi":                {},
	"documents and settings":    {},
}

// devExcludedDirNames 是可选的开发缓存目录规则。
var devExcludedDirNames = map[string]struct{}{
	".git":         {},
	".venv":        {},
	"venv":         {},
	"__pycache__":  {},
	"node_modules": {},
	"target":       {},
	"onedrivetemp": {},
}

// excludedDirName 报告目录名按当前选项是否应被排除（忽略大小写）。
func (options FilterOptions) excludedDirName(name string) bool {
	lower := strings.ToLower(name)
	if _, skip := alwaysExcludedDirNames[lower]; skip {
		return true
	}
	if options.ExcludeSystemDirs {
		if _, skip := systemExcludedDirNames[lower]; skip {
			return true
		}
	}
	if options.ExcludeDevCaches {
		if _, skip := devExcludedDirNames[lower]; skip {
			return true
		}
	}
	return false
}

// FilterExcluded 删除被排除目录及其全部后代条目。
// 目录关系通过 MFT 记录号连接；父目录不在列表中的条目按顶层处理。
func FilterExcluded(raw []RawEntry, options FilterOptions) []RawEntry {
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
		excluded := options.excludedDirName(raw[idx].Name) || excludedDir(raw[idx].Parent)
		delete(visiting, record)
		memo[record] = excluded
		return excluded
	}

	filtered := make([]RawEntry, 0, len(raw))
	for i := range raw {
		entry := raw[i]
		// 根目录下的 $MFT、$LogFile 等是 NTFS 元数据，不是用户文件。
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
