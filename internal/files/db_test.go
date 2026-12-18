package files

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"koi/internal/modules/ntfs"
)

func TestDatabaseRoundTripAndUSNCatchUp(t *testing.T) {
	databasePath := filepath.Join(t.TempDir(), "files.db")
	scanCalls := 0
	first := NewCatalog(nil)
	first.databasePath = databasePath
	first.scanner = fakeScanner{
		volumes: []ntfs.Volume{{ID: "C:", MountPoint: `C:\`}},
		batches: [][]ntfs.Entry{{
			{Name: "Users", Parent: RootRecord, Record: 10, Flags: ntfs.FlagDirectory},
			{Name: "Alice", Parent: 10, Record: 20, Flags: ntfs.FlagDirectory},
			{Name: "report.txt", Parent: 20, Record: 30, Size: 12, MTime: 100},
		}},
		journal:   ntfs.Journal{JournalID: 7, FirstUSN: 1, NextUSN: 100},
		scanCalls: &scanCalls,
	}
	built, dirty, err := first.loadAll(first.filter)
	if err != nil {
		t.Fatal(err)
	}
	if !dirty || scanCalls != 1 {
		t.Fatalf("initial load dirty=%v scanCalls=%d", dirty, scanCalls)
	}
	first.volumes = built
	first.dirty = dirty
	first.generation++

	// 在保存前应用变更，验证数据库能保存 delta 和删除 tombstone。
	first.volumes[0].applyChanges([]ntfs.Change{{
		USN: 101, Reason: ntfs.ReasonFileDelete, Record: 30, Parent: 20, Name: "report.txt",
	}})
	first.volumes[0].applyChanges([]ntfs.Change{{
		USN: 102, Reason: ntfs.ReasonFileCreate, Record: 31, Parent: 20,
		Name: "saved.txt", Size: 4, MTime: 200,
	}})
	first.volumes[0].checkpoint = 102
	first.dirty = true
	first.generation++
	if err := first.Save(); err != nil {
		t.Fatalf("Save: %v", err)
	}
	if !databaseExists(databasePath) {
		t.Fatal("database was not written")
	}

	// 第二次启动不扫描 MFT，直接从数据库恢复并回放 checkpoint 之后的 USN。
	nextScanCalls := 0
	second := NewCatalog(nil)
	second.databasePath = databasePath
	second.scanner = fakeScanner{
		volumes: []ntfs.Volume{{ID: "C:", MountPoint: `C:\`}},
		batches: [][]ntfs.Entry{{
			{Name: "should-not-scan", Parent: RootRecord, Record: 99},
		}},
		journal:   ntfs.Journal{JournalID: 7, FirstUSN: 1, NextUSN: 104},
		scanCalls: &nextScanCalls,
		changes: func(_ context.Context, volumeID string, since int64) (ntfs.UsnBatch, error) {
			if volumeID != "C:" || since != 102 {
				t.Fatalf("Changes(%q, %d)", volumeID, since)
			}
			return ntfs.UsnBatch{
				JournalID: 7,
				FirstUSN:  1,
				NextUSN:   104,
				Changes: []ntfs.Change{
					{USN: 103, Reason: ntfs.ReasonRenameOldName, Record: 31, Parent: 20, Name: "saved.txt"},
					{USN: 104, Reason: ntfs.ReasonRenameNewName, Record: 31, Parent: 20, Name: "renamed.txt", Size: 9, MTime: 300},
				},
			}, nil
		},
	}
	loaded, dirty, err := second.loadAll(second.filter)
	if err != nil {
		t.Fatalf("loadAll: %v", err)
	}
	if nextScanCalls != 0 {
		t.Fatalf("database load scanned MFT %d times", nextScanCalls)
	}
	if !dirty {
		t.Fatal("catch-up should mark the loaded index dirty")
	}
	second.volumes = loaded
	if got := second.Search("report"); len(got) != 0 {
		t.Fatalf("deleted file restored from database: %+v", got)
	}
	if got := second.Search("saved"); len(got) != 0 {
		t.Fatalf("old rename name remained: %+v", got)
	}
	got := second.Search("renamed")
	if len(got) != 1 || got[0].Path != `C:\Users\Alice\renamed.txt` || got[0].Size != 9 {
		t.Fatalf("caught-up result = %+v", got)
	}
	if loaded[0].checkpoint != 104 {
		t.Fatalf("checkpoint = %d, want 104", loaded[0].checkpoint)
	}
}

func TestDatabaseFallbackOnCorruptionAndJournalReset(t *testing.T) {
	dir := t.TempDir()
	databasePath := filepath.Join(dir, "files.db")
	volume := ntfs.Volume{ID: "C:", MountPoint: `C:\`}
	entry := ntfs.Entry{Name: "alpha.txt", Parent: RootRecord, Record: 20, Size: 10, MTime: 100}

	save := func() {
		t.Helper()
		catalog := NewCatalog(nil)
		catalog.databasePath = databasePath
		catalog.scanner = fakeScanner{
			volumes: []ntfs.Volume{volume},
			batches: [][]ntfs.Entry{{entry}},
			journal: ntfs.Journal{JournalID: 1, FirstUSN: 0, NextUSN: 100},
		}
		built, dirty, err := catalog.loadAll(catalog.filter)
		if err != nil {
			t.Fatal(err)
		}
		catalog.volumes = built
		catalog.dirty = dirty
		catalog.generation++
		if err := catalog.Save(); err != nil {
			t.Fatal(err)
		}
	}

	// 损坏数据库必须回退到全量扫描，而不是让应用启动失败。
	save()
	data, err := os.ReadFile(databasePath)
	if err != nil {
		t.Fatal(err)
	}
	data[len(data)-8] ^= 0xff
	if err := os.WriteFile(databasePath, data, 0o644); err != nil {
		t.Fatal(err)
	}
	scanCalls := 0
	catalog := NewCatalog(nil)
	catalog.databasePath = databasePath
	catalog.scanner = fakeScanner{
		volumes:   []ntfs.Volume{volume},
		batches:   [][]ntfs.Entry{{entry}},
		journal:   ntfs.Journal{JournalID: 1, FirstUSN: 0, NextUSN: 100},
		scanCalls: &scanCalls,
	}
	if _, _, err := catalog.loadAll(catalog.filter); err != nil {
		t.Fatalf("corrupt database fallback: %v", err)
	}
	if scanCalls != 1 {
		t.Fatalf("corrupt database scanCalls = %d, want 1", scanCalls)
	}

	// Journal 回绕（checkpoint 早于 first_usn）必须触发重新扫描。
	save()
	scanCalls = 0
	catalog = NewCatalog(nil)
	catalog.databasePath = databasePath
	catalog.scanner = fakeScanner{
		volumes:   []ntfs.Volume{volume},
		batches:   [][]ntfs.Entry{{entry}},
		journal:   ntfs.Journal{JournalID: 1, FirstUSN: 200, NextUSN: 300},
		scanCalls: &scanCalls,
	}
	if _, _, err := catalog.loadAll(catalog.filter); err != nil {
		t.Fatalf("wrapped journal fallback: %v", err)
	}
	if scanCalls != 1 {
		t.Fatalf("wrapped journal scanCalls = %d, want 1", scanCalls)
	}

	// Journal ID 变化同样不能复用旧快照。
	save()
	scanCalls = 0
	catalog = NewCatalog(nil)
	catalog.databasePath = databasePath
	catalog.scanner = fakeScanner{
		volumes:   []ntfs.Volume{volume},
		batches:   [][]ntfs.Entry{{entry}},
		journal:   ntfs.Journal{JournalID: 2, FirstUSN: 0, NextUSN: 100},
		scanCalls: &scanCalls,
	}
	if _, _, err := catalog.loadAll(catalog.filter); err != nil {
		t.Fatalf("journal id fallback: %v", err)
	}
	if scanCalls != 1 {
		t.Fatalf("journal id scanCalls = %d, want 1", scanCalls)
	}

	// 过滤规则变化后旧数据库不再匹配，必须重新扫描。
	save()
	scanCalls = 0
	catalog = NewCatalog(nil, FilterOptions{IgnorePaths: []string{"windows"}})
	catalog.databasePath = databasePath
	catalog.scanner = fakeScanner{
		volumes:   []ntfs.Volume{volume},
		batches:   [][]ntfs.Entry{{entry}},
		journal:   ntfs.Journal{JournalID: 1, FirstUSN: 0, NextUSN: 100},
		scanCalls: &scanCalls,
	}
	if _, _, err := catalog.loadAll(catalog.filter); err != nil {
		t.Fatalf("filter mismatch fallback: %v", err)
	}
	if scanCalls != 1 {
		t.Fatalf("filter mismatch scanCalls = %d, want 1", scanCalls)
	}
}

func TestDatabaseRoundTripHardLinks(t *testing.T) {
	databasePath := filepath.Join(t.TempDir(), "files.db")
	state := &volumeState{
		id:   "C:",
		root: `C:\`,
		base: Build(FilterExcluded([]RawEntry{
			{Name: "Users", Parent: RootRecord, Record: 10, Flags: FlagDirectory},
			{Name: "Alice", Parent: 10, Record: 20, Flags: FlagDirectory},
			{Name: "a.txt", Parent: 20, Record: 30, Size: 1, MTime: 10},
			{Name: "b.txt", Parent: 20, Record: 30, Size: 1, MTime: 10},
		}, FilterOptions{})),
		journalActive: true,
		journalID:     1,
		checkpoint:    1,
	}
	state.applyChanges([]ntfs.Change{{
		USN: 2, Reason: ntfs.ReasonDataExtend, Record: 30, Parent: 20,
		Name: "a.txt", Size: 9, MTime: 20,
	}})
	if err := writeDatabase(databasePath, FilterOptions{}, snapshotVolumes([]*volumeState{state})); err != nil {
		t.Fatalf("writeDatabase: %v", err)
	}
	volumes, err := readDatabase(databasePath, FilterOptions{})
	if err != nil {
		t.Fatalf("readDatabase: %v", err)
	}
	catalog := NewCatalog(nil)
	catalog.volumes = volumes
	for _, query := range []string{"a.txt", "b.txt"} {
		got := catalog.Search(query)
		if len(got) != 1 || got[0].Size != 9 || got[0].MTime.Unix() != 20 {
			t.Fatalf("search %q = %+v", query, got)
		}
	}
}
