package clipboard

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/transfer"
)

func testPNG(t *testing.T, width, height int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestFromDataKeepsAllRepresentations(t *testing.T) {
	pngData := testPNG(t, 2, 3)
	data := transfer.New(transfer.NewItem(
		transfer.Bytes(transfer.Text, []byte("hello")),
		transfer.Bytes(transfer.HTML, []byte("<b>hello</b>")),
		transfer.Bytes(transfer.PNG, pngData),
		transfer.Bytes(transfer.Format("application/x-custom"), []byte{1, 2, 3}),
	))
	entry, ok := FromData(data, time.Unix(10, 0))
	if !ok {
		t.Fatal("FromData returned no entry")
	}
	if entry.Kind != KindImage {
		t.Fatalf("Kind = %q, want image", entry.Kind)
	}
	if entry.ImageWidth != 2 || entry.ImageHeight != 3 || entry.ImageSize != int64(len(pngData)) {
		t.Fatalf("image metadata = %dx%d size %d", entry.ImageWidth, entry.ImageHeight, entry.ImageSize)
	}
	if len(entry.Formats) != 4 {
		t.Fatalf("formats = %d, want 4", len(entry.Formats))
	}
	if got := entry.Text(); got != "hello" {
		t.Fatalf("Text = %q", got)
	}
	if !bytes.Equal(entry.ImagePNG(), pngData) {
		t.Fatal("ImagePNG differs")
	}
	roundTrip, ok := FromData(entry.Data(), entry.CapturedAt)
	if !ok || !SameEntry(entry, roundTrip) {
		t.Fatal("Data round-trip lost representations")
	}
}

func TestFromDataSkipsUnreadableRepresentation(t *testing.T) {
	data := transfer.New(transfer.NewItem(
		transfer.Bytes(transfer.Text, []byte("kept")),
		transfer.Lazy(transfer.HTML, func() ([]byte, error) { return nil, errors.New("boom") }),
		transfer.Bytes(transfer.Markdown, []byte("also kept")),
	))
	entry, ok := FromData(data, time.Unix(1, 0))
	if !ok {
		t.Fatal("FromData returned no entry")
	}
	if entry.Kind != KindText {
		t.Fatalf("Kind = %q", entry.Kind)
	}
	for _, info := range entry.Formats {
		if info.Format == transfer.HTML {
			t.Fatal("unreadable format was kept")
		}
	}
	if len(entry.Formats) != 2 || entry.Text() != "kept" {
		t.Fatalf("remaining formats = %+v, text = %q", entry.Formats, entry.Text())
	}
}

func TestFromDataFilesMetadata(t *testing.T) {
	dir := t.TempDir()
	present := filepath.Join(dir, "note.txt")
	if err := os.WriteFile(present, []byte("12345"), 0o644); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(dir, "gone.txt")
	data, err := transfer.FileData(present, missing)
	if err != nil {
		t.Fatal(err)
	}
	entry, ok := FromData(data, time.Unix(2, 0))
	if !ok || entry.Kind != KindFiles {
		t.Fatalf("entry = %+v ok=%v", entry, ok)
	}
	if len(entry.Files) != 2 {
		t.Fatalf("files = %d", len(entry.Files))
	}
	if entry.Files[0].Name != "note.txt" || entry.Files[0].Size != 5 || entry.Files[0].Missing {
		t.Fatalf("present file = %+v", entry.Files[0])
	}
	if entry.Files[1].Name != "gone.txt" || entry.Files[1].Size != -1 || !entry.Files[1].Missing {
		t.Fatalf("missing file = %+v", entry.Files[1])
	}
}

func TestHistoryOrderFilterAndSameEntry(t *testing.T) {
	history := NewHistory()
	first, ok := history.Add(transfer.TextData("first apple"), time.Unix(1, 0))
	if !ok {
		t.Fatal("first not added")
	}
	history.Add(transfer.TextData("second banana"), time.Unix(2, 0))
	thirdData := transfer.New(transfer.NewItem(
		transfer.Bytes(transfer.Text, []byte("third apple")),
		transfer.Bytes(transfer.HTML, []byte("<b>third apple</b>")),
	))
	third, ok := history.Add(thirdData, time.Unix(3, 0))
	if !ok {
		t.Fatal("third not added")
	}
	entries := history.Entries()
	if len(entries) != 3 || entries[0].ID != third.ID || entries[2].ID != first.ID {
		t.Fatalf("order = %+v", entries)
	}
	filtered := Filter(entries, "APPLE")
	if len(filtered) != 2 || filtered[0].ID != third.ID || filtered[1].ID != first.ID {
		t.Fatalf("filtered = %+v", filtered)
	}
	if len(Filter(entries, "png")) != 0 {
		t.Fatal("unexpected format match")
	}
	if !SameEntry(entries[0], third) || SameEntry(entries[1], entries[2]) {
		t.Fatal("SameEntry comparison failed")
	}
	found, ok := history.Find(third.ID)
	if !ok || !SameEntry(found, third) {
		t.Fatal("Find failed")
	}
}

func TestHistoryLimits(t *testing.T) {
	textData := func(s string) transfer.Data {
		return transfer.New(transfer.NewItem(transfer.Bytes(transfer.Text, []byte(s))))
	}
	history := newHistory(2, 10)
	first, ok := history.Add(textData("aaaa"), time.Unix(1, 0))
	if !ok {
		t.Fatal("first not added")
	}
	second, ok := history.Add(textData("bbbb"), time.Unix(2, 0))
	if !ok {
		t.Fatal("second not added")
	}
	third, ok := history.Add(textData("cccc"), time.Unix(3, 0))
	if !ok {
		t.Fatal("third not added")
	}
	entries := history.Entries()
	if len(entries) != 2 || entries[0].ID != third.ID || entries[1].ID != second.ID {
		t.Fatalf("byte-capped entries = %+v", entries)
	}
	if _, ok := history.Find(first.ID); ok {
		t.Fatal("oldest entry survived byte cap")
	}
	if _, ok := history.Add(textData("0123456789A"), time.Unix(4, 0)); ok {
		t.Fatal("oversized entry was stored")
	}
	if !history.Delete(third.ID) {
		t.Fatal("delete failed")
	}
	fourth, ok := history.Add(textData("dddd"), time.Unix(5, 0))
	if !ok {
		t.Fatal("fourth not added")
	}
	fifth, ok := history.Add(textData("eeee"), time.Unix(6, 0))
	if !ok {
		t.Fatal("fifth not added")
	}
	entries = history.Entries()
	if len(entries) != 2 || entries[0].ID != fifth.ID || entries[1].ID != fourth.ID {
		t.Fatalf("entries after delete and byte cap = %+v", entries)
	}
	if _, ok := history.Find(second.ID); ok {
		t.Fatal("oldest entry survived after delete")
	}

	countHistory := newHistory(2, 1024)
	if _, ok := countHistory.Add(textData("one"), time.Unix(1, 0)); !ok {
		t.Fatal("one not added")
	}
	oldest, ok := countHistory.Add(textData("two"), time.Unix(2, 0))
	if !ok {
		t.Fatal("two not added")
	}
	newest, ok := countHistory.Add(textData("three"), time.Unix(3, 0))
	if !ok {
		t.Fatal("three not added")
	}
	entries = countHistory.Entries()
	if len(entries) != 2 || entries[0].ID != newest.ID || entries[1].ID != oldest.ID {
		t.Fatalf("count-capped entries = %+v", entries)
	}
}
