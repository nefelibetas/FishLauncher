package files

import "testing"

func TestFilterExcludedIgnorePaths(t *testing.T) {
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

	// 默认不启用可选规则：$ 开头的 NTFS 元数据和目录也保留。
	got := namesOf(FilterExcluded(raw, FilterOptions{}))
	want := []string{
		"$Extend", "inside", "$Recycle.Bin", "old.txt",
		"Windows", "notepad.exe",
		"Users", "Alice", "doc.txt", "node_modules", "pkg.js", "Project", "main.go",
		"$MFT",
	}
	assertNames(t, got, want)

	// 启用 $ 开头的系统目录规则：目录及其后代被移除。
	got = namesOf(FilterExcluded(raw, FilterOptions{IgnorePaths: []string{"$extend", "$recycle.bin"}}))
	want = []string{
		"Windows", "notepad.exe",
		"Users", "Alice", "doc.txt", "node_modules", "pkg.js", "Project", "main.go",
		"$MFT",
	}
	assertNames(t, got, want)

	// 启用 Windows 路径：Windows 及其后代被移除。
	got = namesOf(FilterExcluded(raw, FilterOptions{IgnorePaths: []string{"windows"}}))
	want = []string{
		"$Extend", "inside", "$Recycle.Bin", "old.txt",
		"Users", "Alice", "doc.txt", "node_modules", "pkg.js", "Project", "main.go",
		"$MFT",
	}
	assertNames(t, got, want)

	// 启用 node_modules 路径：node_modules 及其后代被移除。
	got = namesOf(FilterExcluded(raw, FilterOptions{IgnorePaths: []string{"node_modules"}}))
	want = []string{
		"$Extend", "inside", "$Recycle.Bin", "old.txt",
		"Windows", "notepad.exe",
		"Users", "Alice", "doc.txt", "Project", "main.go",
		"$MFT",
	}
	assertNames(t, got, want)

	// 三条都启用。
	got = namesOf(FilterExcluded(raw, FilterOptions{IgnorePaths: []string{"windows", "node_modules", "$extend", "$recycle.bin"}}))
	want = []string{"Users", "Alice", "doc.txt", "Project", "main.go", "$MFT"}
	assertNames(t, got, want)
}

func TestDefaultIgnoreRulesIncludeSystemPaths(t *testing.T) {
	got := map[string]bool{}
	for _, rule := range DefaultIgnoreRules() {
		if rule.Enabled {
			t.Fatalf("default rule %q is enabled", rule.Path)
		}
		got[rule.Path] = true
	}
	for _, path := range ntfsSystemIgnorePaths {
		if !got[path] {
			t.Fatalf("default rules miss %q", path)
		}
	}
}

func TestMergeDefaultIgnoreRules(t *testing.T) {
	rules := []IgnoreRule{
		{Path: "Windows", Enabled: true},
		{Path: "$Recycle.Bin", Enabled: true},
	}
	merged := MergeDefaultIgnoreRules(rules, 0)
	if len(merged) != len(rules)+len(ntfsSystemIgnorePaths)-1 {
		t.Fatalf("merged = %v", merged)
	}
	if !merged[0].Enabled || merged[0].Path != "Windows" {
		t.Fatalf("existing rule changed: %+v", merged[0])
	}
	if merged[1].Path != "$Recycle.Bin" || !merged[1].Enabled {
		t.Fatalf("user rule changed: %+v", merged[1])
	}
	seen := map[string]int{}
	for _, rule := range merged {
		seen[rule.Path]++
		if rule.Enabled && rule.Path != "Windows" && rule.Path != "$Recycle.Bin" {
			t.Fatalf("new rule %q is enabled", rule.Path)
		}
	}
	for _, path := range ntfsSystemIgnorePaths {
		if seen[path] != 1 {
			t.Fatalf("%q appears %d times", path, seen[path])
		}
	}
	again := MergeDefaultIgnoreRules(merged, IgnoreRulesVersion)
	if len(again) != len(merged) {
		t.Fatalf("current version merged again: %v", again)
	}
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
