package files

import (
	"context"
	"errors"
	"iter"
	"testing"
	"time"

	"fishlauncher/internal/modules/ntfs"
)

type fakeScanner struct {
	volumes []ntfs.Volume
	batches [][]ntfs.Entry
	err     error
}

func (f fakeScanner) Volumes() ([]ntfs.Volume, error) {
	return f.volumes, nil
}

func (f fakeScanner) Scan(context.Context, string) iter.Seq2[[]ntfs.Entry, error] {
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
	catalog := NewCatalog(nil)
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
