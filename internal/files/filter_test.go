package files

import "testing"

func TestFilterExcluded(t *testing.T) {
	raw := []RawEntry{
		{Name: "Windows", Parent: RootRecord, Record: 10, Flags: FlagDirectory},
		{Name: "notepad.exe", Parent: 10, Record: 11},
		{Name: "Users", Parent: RootRecord, Record: 20, Flags: FlagDirectory},
		{Name: "Alice", Parent: 20, Record: 21, Flags: FlagDirectory},
		{Name: "doc.txt", Parent: 21, Record: 22},
		{Name: "node_modules", Parent: 21, Record: 23, Flags: FlagDirectory},
		{Name: "pkg.js", Parent: 23, Record: 24},
		{Name: "Project", Parent: 21, Record: 25, Flags: FlagDirectory},
		{Name: "main.go", Parent: 25, Record: 26},
	}
	raw = append(raw, RawEntry{Name: "$MFT", Parent: RootRecord, Record: 1})
	filtered := FilterExcluded(raw)
	got := make([]string, len(filtered))
	for i := range filtered {
		got[i] = filtered[i].Name
	}
	want := []string{"Users", "Alice", "doc.txt", "Project", "main.go"}
	if len(got) != len(want) {
		t.Fatalf("filtered = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("filtered = %v, want %v", got, want)
		}
	}
}
