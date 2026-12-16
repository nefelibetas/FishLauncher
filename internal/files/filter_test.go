package files

import "testing"

func TestFilterExcludedAlwaysAndIgnorePaths(t *testing.T) {
	raw := []RawEntry{
		{Name: "$Extend", Parent: RootRecord, Record: 2, Flags: FlagDirectory},
		{Name: "inside", Parent: 2, Record: 3},
		{Name: "$Recycle.Bin", Parent: RootRecord, Record: 4, Flags: FlagDirectory},
		{Name: "old.txt", Parent: 4, Record: 5},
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

	// 默认不启用可选规则：只排除 NTFS 元数据和更新残留。
	got := namesOf(FilterExcluded(raw, FilterOptions{}))
	want := []string{
		"Windows", "notepad.exe",
		"Users", "Alice", "doc.txt", "node_modules", "pkg.js", "Project", "main.go",
	}
	assertNames(t, got, want)

	// 启用 Windows 路径：Windows 及其后代被移除。
	got = namesOf(FilterExcluded(raw, FilterOptions{IgnorePaths: []string{"windows"}}))
	want = []string{"Users", "Alice", "doc.txt", "node_modules", "pkg.js", "Project", "main.go"}
	assertNames(t, got, want)

	// 启用 node_modules 路径：node_modules 及其后代被移除。
	got = namesOf(FilterExcluded(raw, FilterOptions{IgnorePaths: []string{"node_modules"}}))
	want = []string{"Windows", "notepad.exe", "Users", "Alice", "doc.txt", "Project", "main.go"}
	assertNames(t, got, want)

	// 两条都启用。
	got = namesOf(FilterExcluded(raw, FilterOptions{IgnorePaths: []string{"windows", "node_modules"}}))
	want = []string{"Users", "Alice", "doc.txt", "Project", "main.go"}
	assertNames(t, got, want)
}

func TestFilterOptionsFromRules(t *testing.T) {
	options := FilterOptionsFromRules([]IgnoreRule{
		{Path: "Windows", Enabled: true},
		{Path: ".git", Enabled: false},
		{Path: "NODE_MODULES", Enabled: true},
		{Path: "windows", Enabled: true},
		{Path: " ", Enabled: true},
	})
	want := []string{"node_modules", "windows"}
	if len(options.IgnorePaths) != len(want) {
		t.Fatalf("IgnorePaths = %v, want %v", options.IgnorePaths, want)
	}
	for i := range want {
		if options.IgnorePaths[i] != want[i] {
			t.Fatalf("IgnorePaths = %v, want %v", options.IgnorePaths, want)
		}
	}
}

func namesOf(raw []RawEntry) []string {
	names := make([]string, 0, len(raw))
	for i := range raw {
		names = append(names, raw[i].Name)
	}
	return names
}

func assertNames(t *testing.T, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("filtered = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("filtered = %v, want %v", got, want)
		}
	}
}
