// Package files 提供 NTFS 文件名的紧凑内存索引和搜索。
//
// 索引按名称池组织：名称只保存一次，每个 Entry 引用 NameID。名称按
// 忽略大小写的字典序排列，同一个名称的 Entry 连续存放，便于前缀查询
// 和后续虚拟列表按引用显示。
package files

import (
	"bytes"
	"encoding/binary"
	"runtime"
	"sort"
	"strings"
	"sync"
)

const (
	// parentBits 限制父记录号占用的位数；高 4 位留给 Entry 标志。
	parentBits = 28
	parentMask = (1 << parentBits) - 1
	// startMask 取 Name.Start 的低 31 位；最高位标记名称是否含大写字母。
	startMask = 1<<31 - 1
	upperFlag = 1 << 31
)

// Ref 指向 Index 中的 Entry 下标，搜索结果只保存引用。
type Ref uint32

// Entry 是一个文件名实例，固定 8 字节。
type Entry struct {
	NameID uint32
	// Parent 的低 28 位是父目录记录号，高 4 位是标志。
	Parent uint32
}

// Name 是名称池中的唯一名称，固定 8 字节。
type Name struct {
	// Off 是名称在 arena 中的起始偏移；长度由下一个 Name.Off 推出。
	Off uint32
	// Start 是使用该名称的第一个 Entry 下标；结束位置是下一个
	// Name.Start，最后一个名称结束于 len(entries)。
	Start uint32
}

// BaseRecord 是文件的基础元数据，固定 8 字节。目录、删除等标志
// 放在 Entry 的高 4 位，不在这里重复。
type BaseRecord struct {
	// Size 是文件大小；超过 32 位的值后续放入溢出表。
	Size uint32
	// MTime 是修改时间的 Unix 秒。
	MTime uint32
}

// recordSlot 是构建索引时临时的“记录号 → Entry”映射。
// 构建完成后会按 Record 排序并增量编码进 Index.records，不常驻该结构。
type recordSlot struct {
	Record uint32
	Slot   uint32
}

const recordBlockSize = 64

// recordBlock 是增量编码记录块的头：first 是块内第一条的 Record，
// off 是它在 Index.records 中的起始字节偏移。
type recordBlock struct {
	first uint32
	off   uint32
}

// Index 是构建完成后只读的文件名索引。
type Index struct {
	arena        []byte
	names        []Name
	entries      []Entry
	bases        []BaseRecord
	records      []byte
	recordBlocks []recordBlock
}

// RawEntry 是构建索引时的输入条目。
type RawEntry struct {
	Name   string
	Parent uint32
	Record uint32
	Size   uint32
	MTime  uint32
	Flags  uint16
}

// Build 从原始条目构建紧凑索引。名称去重、按忽略大小写的字典序排序，
// 再把同一个名称的 Entry 放在一起。
func Build(raw []RawEntry) *Index {
	if len(raw) == 0 {
		return &Index{}
	}

	// 名称去重。大小写不同的名称是不同的名称池项，保留原始大小写。
	unique := make(map[string]uint32, len(raw))
	texts := make([]string, 0, len(raw))
	rawIDs := make([]uint32, len(raw))
	for i := range raw {
		name := raw[i].Name
		id, ok := unique[name]
		if !ok {
			id = uint32(len(texts))
			unique[name] = id
			texts = append(texts, name)
		}
		rawIDs[i] = id
	}

	// 排序键只用于构建；名称本身仍保留原始大小写。
	keys := make([]string, len(texts))
	for i, text := range texts {
		keys[i] = fold(text)
	}
	order := make([]uint32, len(texts))
	for i := range order {
		order[i] = uint32(i)
	}
	sort.Slice(order, func(i, j int) bool {
		a, b := order[i], order[j]
		if keys[a] != keys[b] {
			return keys[a] < keys[b]
		}
		return a < b
	})

	// 名称按排序后的顺序写入 arena，偏移天然单调递增。
	var arenaLen int
	for _, id := range order {
		arenaLen += len(texts[id])
	}
	arena := make([]byte, 0, arenaLen)
	names := make([]Name, len(order))
	nameByRaw := make([]uint32, len(texts))
	for k, id := range order {
		names[k].Off = uint32(len(arena))
		arena = append(arena, texts[id]...)
		nameByRaw[id] = uint32(k)
	}

	// 计算每个名称的 Entry 区间。
	starts := make([]uint32, len(names)+1)
	for i := range rawIDs {
		nameID := nameByRaw[rawIDs[i]]
		starts[nameID+1]++
	}
	for i := 1; i < len(starts); i++ {
		starts[i] += starts[i-1]
	}
	for i := range names {
		names[i].Start = starts[i]
		if hasUpperASCII(texts[order[i]]) {
			names[i].Start |= upperFlag
		}
	}
	cursor := make([]uint32, len(names))
	copy(cursor, starts[:len(names)])

	entries := make([]Entry, len(raw))
	bases := make([]BaseRecord, len(raw))
	records := make([]recordSlot, len(raw))
	for i := range raw {
		nameID := nameByRaw[rawIDs[i]]
		slot := cursor[nameID]
		cursor[nameID]++
		entries[slot] = Entry{
			NameID: nameID,
			Parent: (raw[i].Parent & parentMask) | uint32(raw[i].Flags&0xF)<<parentBits,
		}
		bases[slot] = BaseRecord{
			Size:  raw[i].Size,
			MTime: raw[i].MTime,
		}
		records[slot] = recordSlot{Record: raw[i].Record, Slot: slot}
	}
	sort.Slice(records, func(i, j int) bool {
		if records[i].Record != records[j].Record {
			return records[i].Record < records[j].Record
		}
		return records[i].Slot < records[j].Slot
	})
	encodedRecords, recordBlocks := encodeRecords(records)

	return &Index{
		arena:        arena,
		names:        names,
		entries:      entries,
		bases:        bases,
		records:      encodedRecords,
		recordBlocks: recordBlocks,
	}
}

// encodeRecords 按 Record 排序后做增量编码：块内第一条存 delta 0，
// 后续条目存相对前一条的 uvarint delta，再跟 4 字节 Slot。
// 每 recordBlockSize 条记录建立一个块头，支持按 Record 二分定位。
func encodeRecords(pairs []recordSlot) ([]byte, []recordBlock) {
	if len(pairs) == 0 {
		return nil, nil
	}
	blocks := make([]recordBlock, 0, (len(pairs)+recordBlockSize-1)/recordBlockSize)
	data := make([]byte, 0, len(pairs)*5)
	var prev uint32
	for i, pair := range pairs {
		if i%recordBlockSize == 0 {
			blocks = append(blocks, recordBlock{first: pair.Record, off: uint32(len(data))})
			prev = pair.Record
			data = binary.AppendUvarint(data, 0)
		} else {
			data = binary.AppendUvarint(data, uint64(pair.Record-prev))
			prev = pair.Record
		}
		data = binary.LittleEndian.AppendUint32(data, pair.Slot)
	}
	return data, blocks
}

// Stats 是索引各部分的实际占用。
type Stats struct {
	Entries      int
	UniqueNames  int
	ArenaBytes   int
	NamesBytes   int
	EntriesBytes int
	BasesBytes   int
	RecordsBytes int
	TotalBytes   int64
}

// Stats 返回索引的实际内存占用。
func (index *Index) Stats() Stats {
	if index == nil {
		return Stats{}
	}
	stats := Stats{
		Entries:      len(index.entries),
		UniqueNames:  len(index.names),
		ArenaBytes:   len(index.arena),
		NamesBytes:   len(index.names) * 8,
		EntriesBytes: len(index.entries) * 8,
		BasesBytes:   len(index.bases) * 8,
		RecordsBytes: len(index.records) + len(index.recordBlocks)*8,
	}
	stats.TotalBytes = int64(stats.ArenaBytes + stats.NamesBytes + stats.EntriesBytes + stats.BasesBytes + stats.RecordsBytes)
	return stats
}

// SlotForRecord 返回 MFT 记录号对应的 Entry 下标。
// 找不到记录时返回 false。
func (index *Index) SlotForRecord(record uint32) (Ref, bool) {
	if index == nil || len(index.recordBlocks) == 0 {
		return 0, false
	}
	blockIndex := sort.Search(len(index.recordBlocks), func(i int) bool {
		return index.recordBlocks[i].first > record
	}) - 1
	if blockIndex < 0 {
		return 0, false
	}
	block := index.recordBlocks[blockIndex]
	pos := int(block.off)
	current := block.first
	for j := range recordBlockSize {
		if pos >= len(index.records) {
			break
		}
		delta, n := binary.Uvarint(index.records[pos:])
		if n <= 0 {
			return 0, false
		}
		pos += n
		if pos+4 > len(index.records) {
			return 0, false
		}
		slot := binary.LittleEndian.Uint32(index.records[pos:])
		pos += 4
		if j > 0 {
			current += uint32(delta)
		}
		if current == record {
			return Ref(slot), true
		}
		if current > record {
			return 0, false
		}
	}
	return 0, false
}

// SlotsForRecord 返回记录号对应的全部槽位；硬链接会让同一记录号对应多个
// 名称条目。
func (index *Index) SlotsForRecord(record uint32) []Ref {
	if index == nil || len(index.recordBlocks) == 0 {
		return nil
	}
	blocks := index.recordBlocks
	var refs []Ref
	scan := func(blockIndex int) {
		block := blocks[blockIndex]
		pos := int(block.off)
		end := len(index.records)
		if blockIndex+1 < len(blocks) {
			end = int(blocks[blockIndex+1].off)
		}
		current := block.first
		for j := 0; pos < end; j++ {
			delta, n := binary.Uvarint(index.records[pos:])
			if n <= 0 {
				return
			}
			pos += n
			if pos+4 > len(index.records) {
				return
			}
			slot := binary.LittleEndian.Uint32(index.records[pos:])
			pos += 4
			if j > 0 {
				current += uint32(delta)
			}
			if current == record {
				refs = append(refs, Ref(slot))
			} else if current > record {
				return
			}
		}
	}
	// record 可能出现在第一个 first >= record 的块，也可能出现在它前一块
	// 的末尾（同记录号的条目跨块）。
	start := sort.Search(len(blocks), func(i int) bool { return blocks[i].first >= record })
	if start > 0 {
		scan(start - 1)
	}
	for ; start < len(blocks) && blocks[start].first == record; start++ {
		scan(start)
	}
	return refs
}

// EntryCount 返回 Entry 数量。
func (index *Index) EntryCount() int {
	if index == nil {
		return 0
	}
	return len(index.entries)
}

// Search 返回匹配的 Entry 引用；调用方可以用 SearchInto 复用结果切片。
func (index *Index) Search(query string) []Ref {
	return index.SearchInto(query, nil)
}

// SearchInto 把匹配的 Entry 引用追加到 dst 并返回。前缀匹配先返回，
// 包含匹配随后；两层内部都保持名称顺序。
func (index *Index) SearchInto(query string, dst []Ref) []Ref {
	if index == nil || len(index.entries) == 0 {
		return dst
	}
	q := []byte(fold(strings.TrimSpace(query)))
	if len(q) == 0 {
		return dst
	}

	// 名称已按忽略大小写的字典序排列，前缀从 lower bound 开始。
	lower := sort.Search(len(index.names), func(k int) bool {
		return index.compareNameQuery(k, q) >= 0
	})
	prefixEnd := lower
	for prefixEnd < len(index.names) && index.hasPrefix(prefixEnd, q) {
		prefixEnd++
	}
	prefixRefs := index.collectRange(lower, prefixEnd, q, true)
	containsRefs := index.collectRanges([][2]int{
		{0, lower},
		{prefixEnd, len(index.names)},
	}, q)
	dst = append(dst, prefixRefs...)
	return append(dst, containsRefs...)
}

// EntryAt 返回引用对应的 Entry。
func (index *Index) EntryAt(ref Ref) (Entry, bool) {
	if index == nil || int(ref) >= len(index.entries) {
		return Entry{}, false
	}
	return index.entries[ref], true
}

// NameBytes 返回 NameID 对应的原始名称字节。
func (index *Index) NameBytes(nameID uint32) []byte {
	if index == nil || int(nameID) >= len(index.names) {
		return nil
	}
	return index.nameAt(int(nameID))
}

// BaseAt 返回引用对应的基础元数据。
func (index *Index) BaseAt(ref Ref) (BaseRecord, bool) {
	if index == nil || int(ref) >= len(index.bases) {
		return BaseRecord{}, false
	}
	return index.bases[ref], true
}

// ParentRecord 返回 Entry 的父记录号。
func (entry Entry) ParentRecord() uint32 {
	return entry.Parent & parentMask
}

// EntryFlags 返回 Entry 的标志。
func (entry Entry) EntryFlags() uint16 {
	return uint16(entry.Parent >> parentBits)
}

// collectRanges 并行扫描名称区间。每个 worker 只读索引，结果按区间
// 和名称顺序合并，所以输出顺序与单线程扫描一致。
func (index *Index) collectRanges(ranges [][2]int, query []byte) []Ref {
	total := 0
	for _, span := range ranges {
		if span[1] > span[0] {
			total += span[1] - span[0]
		}
	}
	if total == 0 {
		return nil
	}
	workers := runtime.GOMAXPROCS(0)
	if workers > runtime.NumCPU() {
		workers = runtime.NumCPU()
	}
	if workers > 8 {
		workers = 8
	}
	if workers <= 1 || total < 200_000 {
		var refs []Ref
		for _, span := range ranges {
			refs = index.collectRangeInto(refs, span[0], span[1], query, false)
		}
		return refs
	}

	// 把总名称数切成 workers 个连续任务；任务边界跨区间时依次消费。
	chunks := make([][2]int, 0, workers)
	remaining := total
	cursor := 0
	for remaining > 0 {
		want := (remaining + workers - 1) / workers
		chunk := [2]int{cursor, cursor + want}
		chunks = append(chunks, chunk)
		cursor += want
		remaining -= want
		workers--
	}
	// 上面的 chunk 坐标是“展开后的名称序号”，映射回具体区间。
	type job struct {
		start int
		end   int
	}
	jobs := make([]job, 0, len(chunks))
	rangeIndex := 0
	rangeOffset := 0
	for _, chunk := range chunks {
		left := chunk[0]
		right := chunk[1]
		for left < right && rangeIndex < len(ranges) {
			span := ranges[rangeIndex]
			length := span[1] - span[0]
			if length <= 0 {
				rangeIndex++
				rangeOffset = 0
				continue
			}
			take := min(right-left, length-rangeOffset)
			jobs = append(jobs, job{start: span[0] + rangeOffset, end: span[0] + rangeOffset + take})
			left += take
			rangeOffset += take
			if rangeOffset == length {
				rangeIndex++
				rangeOffset = 0
			}
		}
	}

	results := make([][]Ref, len(jobs))
	var wg sync.WaitGroup
	for i := range jobs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			results[i] = index.collectRange(jobs[i].start, jobs[i].end, query, false)
		}(i)
	}
	wg.Wait()

	var refs []Ref
	for _, part := range results {
		refs = append(refs, part...)
	}
	return refs
}

func (index *Index) collectRange(start, end int, query []byte, prefix bool) []Ref {
	return index.collectRangeInto(nil, start, end, query, prefix)
}

func (index *Index) collectRangeInto(dst []Ref, start, end int, query []byte, prefix bool) []Ref {
	if start >= end {
		return dst
	}
	if cap(dst) == 0 {
		dst = make([]Ref, 0, end-start)
	}
	for k := start; k < end; k++ {
		if prefix || index.contains(k, query) {
			dst = index.appendEntries(dst, k)
		}
	}
	return dst
}

func (index *Index) appendEntries(dst []Ref, nameID int) []Ref {
	start := index.names[nameID].Start & startMask
	end := uint32(len(index.entries))
	if nameID+1 < len(index.names) {
		end = index.names[nameID+1].Start & startMask
	}
	for i := start; i < end; i++ {
		dst = append(dst, Ref(i))
	}
	return dst
}

func (index *Index) compareNameQuery(nameID int, query []byte) int {
	name := index.nameAt(nameID)
	if !index.hasUpper(nameID) {
		return bytes.Compare(name, query)
	}
	return compareNameQuery(name, query)
}

func (index *Index) hasPrefix(nameID int, query []byte) bool {
	name := index.nameAt(nameID)
	if !index.hasUpper(nameID) {
		return bytes.HasPrefix(name, query)
	}
	return hasPrefixFold(name, query)
}

func (index *Index) contains(nameID int, query []byte) bool {
	name := index.nameAt(nameID)
	if !index.hasUpper(nameID) {
		return bytes.Contains(name, query)
	}
	return containsFold(name, query)
}

func (index *Index) hasUpper(nameID int) bool {
	return index.names[nameID].Start&upperFlag != 0
}

func (index *Index) nameAt(nameID int) []byte {
	start := index.names[nameID].Off
	end := uint32(len(index.arena))
	if nameID+1 < len(index.names) {
		end = index.names[nameID+1].Off
	}
	return index.arena[start:end]
}

func hasUpperASCII(s string) bool {
	for i := range len(s) {
		if s[i] >= 'A' && s[i] <= 'Z' {
			return true
		}
	}
	return false
}

// fold 返回 ASCII 忽略大小写后的字符串。没有大写字母时直接复用原串，
// 避免构建索引时为常见的小写名称额外分配。
func fold(s string) string {
	for i := range len(s) {
		if s[i] >= 'A' && s[i] <= 'Z' {
			b := []byte(s)
			for j := i; j < len(b); j++ {
				if b[j] >= 'A' && b[j] <= 'Z' {
					b[j] += 'a' - 'A'
				}
			}
			return string(b)
		}
	}
	return s
}

func foldByte(b byte) byte {
	if b >= 'A' && b <= 'Z' {
		return b + 'a' - 'A'
	}
	return b
}

func compareNameQuery(name, query []byte) int {
	n := min(len(query), len(name))
	for i := range n {
		a, b := foldByte(name[i]), query[i]
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
	}
	switch {
	case len(name) < len(query):
		return -1
	case len(name) > len(query):
		return 1
	default:
		return 0
	}
}

func hasPrefixFold(name, query []byte) bool {
	if len(name) < len(query) {
		return false
	}
	for i := range query {
		if foldByte(name[i]) != query[i] {
			return false
		}
	}
	return true
}

func containsFold(name, query []byte) bool {
	if len(query) == 0 {
		return true
	}
	if len(name) < len(query) {
		return false
	}
	first := query[0]
	last := len(name) - len(query)
	for i := 0; i <= last; i++ {
		if foldByte(name[i]) != first {
			continue
		}
		j := 1
		for ; j < len(query); j++ {
			if foldByte(name[i+j]) != query[j] {
				break
			}
		}
		if j == len(query) {
			return true
		}
	}
	return false
}
