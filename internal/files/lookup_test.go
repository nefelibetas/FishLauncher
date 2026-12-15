package files

import "testing"

func TestSearchLimitAndPath(t *testing.T) {
	raw := []RawEntry{
		{Name: "users", Parent: RootRecord, Record: 10, Flags: FlagDirectory},
		{Name: "alice", Parent: 10, Record: 20, Flags: FlagDirectory},
		{Name: "report.txt", Parent: 20, Record: 30, Size: 12, MTime: 100},
		{Name: "report2.txt", Parent: 20, Record: 31, Size: 34, MTime: 200},
		{Name: "other.txt", Parent: 20, Record: 32, Size: 56, MTime: 300},
	}
	index := Build(raw)
	refs := index.SearchLimit("report", 1)
	if len(refs) != 1 {
		t.Fatalf("limit 1 returned %d refs", len(refs))
	}
	slot, ok := index.SlotForRecord(30)
	if !ok {
		t.Fatal("record 30 not found")
	}
	path, ok := index.PathOf(slot, `C:\`)
	if !ok || path != `C:\users\alice\report.txt` {
		t.Fatalf("path = %q, %v", path, ok)
	}
	all := index.SearchLimit("report", 10)
	if len(all) != 2 {
		t.Fatalf("limit 10 returned %d refs", len(all))
	}
	if got := index.SearchLimit("", 10); got != nil {
		t.Fatalf("empty query = %v", got)
	}
	if got := index.SearchLimit("report", 0); got != nil {
		t.Fatalf("zero limit = %v", got)
	}
}
