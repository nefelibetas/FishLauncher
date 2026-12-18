package files

import (
	"fmt"
	"strings"
	"testing"
	"unsafe"
)

func TestStructSizes(t *testing.T) {
	if got, want := unsafe.Sizeof(Entry{}), uintptr(8); got != want {
		t.Fatalf("Entry size = %d, want %d", got, want)
	}
	if got, want := unsafe.Sizeof(Name{}), uintptr(8); got != want {
		t.Fatalf("Name size = %d, want %d", got, want)
	}
	if got, want := unsafe.Sizeof(BaseRecord{}), uintptr(8); got != want {
		t.Fatalf("BaseRecord size = %d, want %d", got, want)
	}
	if got, want := unsafe.Sizeof(recordSlot{}), uintptr(8); got != want {
		t.Fatalf("recordSlot size = %d, want %d", got, want)
	}
}

func TestBuildAndSearch(t *testing.T) {
	index := Build([]RawEntry{
		{Name: "gamma", Parent: 1, Record: 4, Size: 40, MTime: 4},
		{Name: "alpha", Parent: 1, Record: 2, Size: 20, MTime: 2},
		{Name: "beta", Parent: 1, Record: 3, Size: 30, MTime: 3},
		{Name: "alpha", Parent: 2, Record: 5, Size: 50, MTime: 5},
	})

	stats := index.Stats()
	if stats.Entries != 4 || stats.UniqueNames != 3 {
		t.Fatalf("stats = %+v", stats)
	}
	if got, want := stats.ArenaBytes, len("alphabetagamma"); got != want {
		t.Fatalf("arena bytes = %d, want %d", got, want)
	}

	cases := []struct {
		query string
		want  int
	}{
		{"alpha", 2},
		{"AL", 2},
		{"et", 1},
		{"a", 4},
		{"", 0},
		{"zzz", 0},
	}
	for _, tc := range cases {
		refs := index.Search(tc.query)
		if len(refs) != tc.want {
			t.Errorf("Search(%q) = %d refs, want %d", tc.query, len(refs), tc.want)
		}
	}

	// 前缀结果先返回，包含结果随后；名称池按 alpha、beta、gamma 排序。
	refs := index.Search("a")
	names := make([]string, 0, len(refs))
	for _, ref := range refs {
		entry, ok := index.EntryAt(ref)
		if !ok {
			t.Fatalf("EntryAt(%d) not found", ref)
		}
		names = append(names, string(index.NameBytes(entry.NameID)))
	}
	want := []string{"alpha", "alpha", "beta", "gamma"}
	for i := range want {
		if names[i] != want[i] {
			t.Fatalf("names = %v, want %v", names, want)
		}
	}

	// 重复名称的 Entry 必须连续，并且 Parent 与标志能正确取回。
	first, _ := index.EntryAt(refs[0])
	second, _ := index.EntryAt(refs[1])
	if first.NameID != second.NameID {
		t.Fatalf("duplicate alpha entries are not adjacent: %+v %+v", first, second)
	}
	if first.ParentRecord() != 1 || second.ParentRecord() != 2 {
		t.Fatalf("parents = %d, %d", first.ParentRecord(), second.ParentRecord())
	}
}

func TestSlotForRecord(t *testing.T) {
	const n = 200
	raw := make([]RawEntry, n)
	for i := range raw {
		raw[i] = RawEntry{
			Name:   fmt.Sprintf("file_%03d.txt", n-1-i),
			Parent: 1,
			Record: uint32(i*2 + 100),
			Size:   uint32(i + 1),
			MTime:  uint32(1_700_000_000 + i),
		}
	}
	index := Build(raw)
	if stats := index.Stats(); stats.RecordsBytes >= n*8 {
		t.Fatalf("RecordsBytes = %d, want < %d", stats.RecordsBytes, n*8)
	}
	for i := range raw {
		slot, ok := index.SlotForRecord(raw[i].Record)
		if !ok {
			t.Fatalf("record %d not found", raw[i].Record)
		}
		base, ok := index.BaseAt(slot)
		if !ok {
			t.Fatalf("slot %d has no base", slot)
		}
		if base.Size != raw[i].Size || base.MTime != raw[i].MTime {
			t.Fatalf("record %d maps to size=%d mtime=%d, want size=%d mtime=%d",
				raw[i].Record, base.Size, base.MTime, raw[i].Size, raw[i].MTime)
		}
		entry, ok := index.EntryAt(slot)
		if !ok {
			t.Fatalf("slot %d has no entry", slot)
		}
		if got := string(index.NameBytes(entry.NameID)); got != raw[i].Name {
			t.Fatalf("record %d maps to name %q, want %q", raw[i].Record, got, raw[i].Name)
		}
	}
	if _, ok := index.SlotForRecord(0); ok {
		t.Fatal("record 0 should not be found")
	}
	if _, ok := index.SlotForRecord(999999); ok {
		t.Fatal("missing record should not be found")
	}
	if _, ok := (*Index)(nil).SlotForRecord(1); ok {
		t.Fatal("nil index should not find records")
	}
}

func TestParallelSearchKeepsOrderAndUniqueness(t *testing.T) {
	const n = 250_000
	raw := make([]RawEntry, n)
	for i := range raw {
		raw[i] = RawEntry{
			Name:   fmt.Sprintf("file_%06d.txt", n-1-i),
			Parent: 1,
			Record: uint32(i + 16),
		}
	}
	index := Build(raw)

	// 并行包含扫描：验证结果不重复。
	refs := index.Search("2")
	if len(refs) == 0 {
		t.Fatal("search returned no results")
	}
	seen := make(map[Ref]struct{}, len(refs))
	for _, ref := range refs {
		if _, ok := seen[ref]; ok {
			t.Fatalf("duplicate ref %d", ref)
		}
		seen[ref] = struct{}{}
		if _, ok := index.EntryAt(ref); !ok {
			t.Fatalf("missing entry %d", ref)
		}
	}

	// 前缀区间应排在包含区间之前。
	refs = index.Search("file_2")
	if len(refs) != 50_000 {
		t.Fatalf("prefix matches = %d, want 50000", len(refs))
	}
	for i, ref := range refs {
		entry, _ := index.EntryAt(ref)
		name := string(index.NameBytes(entry.NameID))
		if !strings.HasPrefix(name, "file_2") {
			t.Fatalf("result %d is not a prefix match: %q", i, name)
		}
	}
}

func TestSlotsForRecordHardLinks(t *testing.T) {
	const links = 100
	raw := make([]RawEntry, 0, links+2)
	raw = append(raw, RawEntry{Name: "before.txt", Parent: 1, Record: 400})
	for i := range links {
		raw = append(raw, RawEntry{
			Name: fmt.Sprintf("link_%03d.txt", i), Parent: uint32(10 + i), Record: 500, Size: 7, MTime: 9,
		})
	}
	raw = append(raw, RawEntry{Name: "after.txt", Parent: 1, Record: 600})
	index := Build(raw)
	refs := index.SlotsForRecord(500)
	if len(refs) != links {
		t.Fatalf("SlotsForRecord(500) = %d slots, want %d", len(refs), links)
	}
	names := make(map[string]bool, links)
	for _, ref := range refs {
		entry, ok := index.EntryAt(ref)
		if !ok {
			t.Fatalf("EntryAt(%d) not found", ref)
		}
		base, ok := index.BaseAt(ref)
		if !ok || base.Size != 7 || base.MTime != 9 {
			t.Fatalf("BaseAt(%d) = %+v ok=%v", ref, base, ok)
		}
		names[string(index.NameBytes(entry.NameID))] = true
	}
	if len(names) != links {
		t.Fatalf("SlotsForRecord(500) returned %d distinct names, want %d", len(names), links)
	}
	if got := index.SlotsForRecord(400); len(got) != 1 {
		t.Fatalf("SlotsForRecord(400) = %d slots, want 1", len(got))
	}
	if got := index.SlotsForRecord(9999); len(got) != 0 {
		t.Fatalf("SlotsForRecord(9999) = %d slots, want 0", len(got))
	}
}
