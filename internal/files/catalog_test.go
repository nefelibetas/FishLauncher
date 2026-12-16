package files

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"testing"
	"time"

	"fishlauncher/internal/modules/ntfs"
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
