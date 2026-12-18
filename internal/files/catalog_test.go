package files

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"testing"
	"time"

	"koi/internal/modules/ntfs"
)

type fakeScanner struct {
	volumes    []ntfs.Volume
	batches    [][]ntfs.Entry
	err        error
	journal    ntfs.Journal
	journalErr error
	changes    func(context.Context, string, int64) (ntfs.UsnBatch, error)
	scanCalls  *int
}

func (f fakeScanner) Volumes() ([]ntfs.Volume, error) {
	return f.volumes, nil
}

func (f fakeScanner) Journal(string) (ntfs.Journal, error) {
	if f.journalErr != nil {
		return ntfs.Journal{}, f.journalErr
	}
	if f.journal == (ntfs.Journal{}) {
		return ntfs.Journal{JournalID: 1, FirstUSN: 0, NextUSN: 100}, nil
	}
	return f.journal, nil
}

func (f fakeScanner) Changes(ctx context.Context, volumeID string, since int64) (ntfs.UsnBatch, error) {
	if f.changes != nil {
		return f.changes(ctx, volumeID, since)
	}
	return ntfs.UsnBatch{}, nil
}

func (f fakeScanner) Scan(context.Context, string) iter.Seq2[[]ntfs.Entry, error] {
	if f.scanCalls != nil {
		*f.scanCalls++
	}
	return func(yield func([]ntfs.Entry, error) bool) {
		if f.err != nil {
			yield(nil, f.err)
			return
		}
		for _, batch := range f.batches {
			if !yield(batch, nil) {
				return
			}
		}
	}
}

func TestCatalogSearchAndExclusion(t *testing.T) {
	catalog := NewCatalog(nil, FilterOptions{IgnorePaths: []string{"windows"}})
	catalog.scanner = fakeScanner{
		volumes: []ntfs.Volume{{ID: "C:", MountPoint: `C:\`, Label: "System"}},
		batches: [][]ntfs.Entry{{
			{Name: "Users", Parent: RootRecord, Record: 10, Flags: ntfs.FlagDirectory},
			{Name: "Alice", Parent: 10, Record: 20, Flags: ntfs.FlagDirectory},
			{Name: "report.txt", Parent: 20, Record: 30, Size: 12, MTime: 100},
			{Name: "Windows", Parent: RootRecord, Record: 40, Flags: ntfs.FlagDirectory},
			{Name: "report.exe", Parent: 40, Record: 41, Size: 20, MTime: 200},
		}},
	}
	built, err := catalog.scanAll()
	if err != nil {
		t.Fatal(err)
	}
	catalog.volumes = built

	results := catalog.Search("report")
	if len(results) != 1 {
		t.Fatalf("results = %+v", results)
	}
	result := results[0]
	if result.Name != "report.txt" || result.Path != `C:\Users\Alice\report.txt` {
		t.Fatalf("result = %+v", result)
	}
	if result.Size != 12 || !result.MTime.Equal(time.Unix(100, 0)) || result.IsDir {
		t.Fatalf("metadata = %+v", result)
	}
	if got := catalog.Search(""); got != nil {
		t.Fatalf("empty query = %+v", got)
	}
}

func TestCatalogSearchPagination(t *testing.T) {
	catalog := NewCatalog(nil)
	batch := make([]ntfs.Entry, 5)
	for i := range batch {
		batch[i] = ntfs.Entry{
			Name:   fmt.Sprintf("report%d.txt", i),
			Parent: RootRecord,
			Record: uint32(i + 10),
			Size:   uint32(i),
			MTime:  100,
		}
	}
	catalog.scanner = fakeScanner{
		volumes: []ntfs.Volume{{ID: "C:", MountPoint: `C:\`}},
		batches: [][]ntfs.Entry{batch},
	}
	built, err := catalog.scanAll()
	if err != nil {
		t.Fatal(err)
	}
	catalog.volumes = built
	results, hasMore := catalog.SearchLimit("report", 2)
	if len(results) != 2 || !hasMore {
		t.Fatalf("first page = %d results, hasMore=%v", len(results), hasMore)
	}
	results, hasMore = catalog.SearchLimit("report", 5)
	if len(results) != 5 || hasMore {
		t.Fatalf("full page = %d results, hasMore=%v", len(results), hasMore)
	}
}

func TestUSNChanges(t *testing.T) {
	state := &volumeState{
		id:   "C:",
		root: `C:\`,
		base: Build(FilterExcluded([]RawEntry{
			{Name: "Users", Parent: RootRecord, Record: 10, Flags: FlagDirectory},
			{Name: "Alice", Parent: 10, Record: 20, Flags: FlagDirectory},
			{Name: "report.txt", Parent: 20, Record: 30, Size: 10, MTime: 100},
		}, FilterOptions{})),
	}
	catalog := NewCatalog(nil)
	catalog.volumes = []*volumeState{state}

	state.applyChanges([]ntfs.Change{{
		USN: 101, Reason: ntfs.ReasonFileCreate, Record: 31, Parent: 20,
		Name: "new.txt", Size: 5, MTime: 200,
	}})
	results := catalog.Search("new")
	if len(results) != 1 || results[0].Path != `C:\Users\Alice\new.txt` || results[0].Size != 5 {
		t.Fatalf("created result = %+v", results)
	}

	state.applyChanges([]ntfs.Change{{
		USN: 102, Reason: ntfs.ReasonDataExtend, Record: 30, Parent: 20,
		Name: "report.txt", Size: 20, MTime: 300,
	}})
	results = catalog.Search("report")
	if len(results) != 1 || results[0].Size != 20 || results[0].MTime.Unix() != 300 {
		t.Fatalf("updated result = %+v", results)
	}

	state.applyChanges([]ntfs.Change{
		{USN: 103, Reason: ntfs.ReasonRenameOldName, Record: 30, Parent: 20, Name: "report.txt"},
		{USN: 104, Reason: ntfs.ReasonRenameNewName, Record: 30, Parent: 20, Name: "renamed.txt", Size: 20, MTime: 300},
	})
	if got := catalog.Search("report"); len(got) != 0 {
		t.Fatalf("old name still found: %+v", got)
	}
	if got := catalog.Search("renamed"); len(got) != 1 || got[0].Path != `C:\Users\Alice\renamed.txt` {
		t.Fatalf("renamed result = %+v", got)
	}

	state.applyChanges([]ntfs.Change{{
		USN: 105, Reason: ntfs.ReasonFileDelete, Record: 31, Parent: 20, Name: "new.txt",
	}})
	if got := catalog.Search("new"); len(got) != 0 {
		t.Fatalf("deleted result still found: %+v", got)
	}
}

func TestUSNChangesPreserveHardLinks(t *testing.T) {
	state := &volumeState{
		id:   "C:",
		root: `C:\`,
		base: Build(FilterExcluded([]RawEntry{
			{Name: "Users", Parent: RootRecord, Record: 10, Flags: FlagDirectory},
			{Name: "Alice", Parent: 10, Record: 20, Flags: FlagDirectory},
			{Name: "report.txt", Parent: 20, Record: 30, Size: 10, MTime: 100},
			{Name: "alias.txt", Parent: 20, Record: 30, Size: 10, MTime: 100},
		}, FilterOptions{})),
	}
	catalog := NewCatalog(nil)
	catalog.volumes = []*volumeState{state}

	if got := catalog.Search("report"); len(got) != 1 || got[0].Path != `C:\Users\Alice\report.txt` {
		t.Fatalf("initial report link = %+v", got)
	}
	if got := catalog.Search("alias"); len(got) != 1 || got[0].Path != `C:\Users\Alice\alias.txt` {
		t.Fatalf("initial alias link = %+v", got)
	}

	// 修改文件元数据后，同一 MFT 记录的所有硬链接都更新。
	state.applyChanges([]ntfs.Change{{
		USN: 101, Reason: ntfs.ReasonDataExtend, Record: 30, Parent: 20,
		Name: "report.txt", Size: 20, MTime: 300,
	}})
	for _, query := range []string{"report", "alias"} {
		got := catalog.Search(query)
		if len(got) != 1 || got[0].Size != 20 || got[0].MTime.Unix() != 300 {
			t.Fatalf("%s after metadata update = %+v", query, got)
		}
	}

	// 删除其中一个链接不影响另一个。
	state.applyChanges([]ntfs.Change{{
		USN: 102, Reason: ntfs.ReasonFileDelete, Record: 30, Parent: 20, Name: "report.txt",
	}})
	if got := catalog.Search("report"); len(got) != 0 {
		t.Fatalf("deleted link still found: %+v", got)
	}
	if got := catalog.Search("alias"); len(got) != 1 || got[0].Size != 20 {
		t.Fatalf("surviving link = %+v", got)
	}

	// 新增硬链接，保留已有链接。
	state.applyChanges([]ntfs.Change{{
		USN: 103, Reason: ntfs.ReasonFileCreate, Record: 30, Parent: 20,
		Name: "third.txt", Size: 20, MTime: 300,
	}})
	if got := catalog.Search("alias"); len(got) != 1 {
		t.Fatalf("alias after adding link = %+v", got)
	}
	if got := catalog.Search("third"); len(got) != 1 || got[0].Path != `C:\Users\Alice\third.txt` {
		t.Fatalf("new link = %+v", got)
	}

	// 删除全部剩余链接后文件消失。
	state.applyChanges([]ntfs.Change{
		{USN: 104, Reason: ntfs.ReasonFileDelete, Record: 30, Parent: 20, Name: "alias.txt"},
		{USN: 105, Reason: ntfs.ReasonFileDelete, Record: 30, Parent: 20, Name: "third.txt"},
	})
	if got := catalog.Search("alias"); len(got) != 0 {
		t.Fatalf("alias after delete = %+v", got)
	}
	if got := catalog.Search("third"); len(got) != 0 {
		t.Fatalf("third after delete = %+v", got)
	}
}

func TestCatalogAccessDenied(t *testing.T) {
	catalog := NewCatalog(nil)
	catalog.scanner = fakeScanner{
		volumes: []ntfs.Volume{{ID: "C:", MountPoint: `C:\`}},
		err:     ntfs.ErrAccessDenied,
	}
	_, err := catalog.scanAll()
	if !errors.Is(err, ntfs.ErrAccessDenied) {
		t.Fatalf("scanAll error = %v", err)
	}
}
