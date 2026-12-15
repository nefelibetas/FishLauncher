package files

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"runtime/debug"
	"sort"
	"strings"
	"testing"
	"time"
)

const scaleEnv = "FILES_SCALE"

type heapSnapshot struct {
	HeapAlloc uint64 `json:"heap_alloc"`
	HeapInuse uint64 `json:"heap_inuse"`
	Sys       uint64 `json:"sys"`
}

type queryResult struct {
	Name     string  `json:"name"`
	Query    string  `json:"query"`
	Matches  int     `json:"matches"`
	P50MS    float64 `json:"p50_ms"`
	P95MS    float64 `json:"p95_ms"`
	ResultMB float64 `json:"result_mb"`
}

type scaleResult struct {
	N         int           `json:"n"`
	Mode      string        `json:"mode"`
	BuildMS   float64       `json:"build_ms"`
	IndexMB   float64       `json:"index_mb"`
	ArenaMB   float64       `json:"arena_mb"`
	NamesMB   float64       `json:"names_mb"`
	EntriesMB float64       `json:"entries_mb"`
	BasesMB   float64       `json:"bases_mb"`
	RecordsMB float64       `json:"records_mb"`
	HeapMB    float64       `json:"heap_mb"`
	WSMB      float64       `json:"ws_mb"`
	PrivateMB float64       `json:"private_mb"`
	Queries   []queryResult `json:"queries"`
}

func TestScale(t *testing.T) {
	if os.Getenv(scaleEnv) == "" {
		t.Skip("set FILES_SCALE=1 to run the file index scale benchmark")
	}
	if os.Getenv("FILES_SCALE_CHILD") == "1" {
		runScaleChild(t)
		return
	}
	if testing.Short() {
		t.Skip("scale benchmark skipped in short mode")
	}

	// 1000 万条只跑全唯一名称；混合重复名称在 300 万验证去重收益。
	cases := []struct {
		size int
		mode string
	}{
		{1_000_000, "unique"},
		{3_000_000, "unique"},
		{10_000_000, "unique"},
		{3_000_000, "mixed"},
		{3_000_000, "mixedcase"},
	}
	for _, tc := range cases {
		result := runScaleProcess(t, tc.size, tc.mode)
		t.Logf(
			"n=%-9d mode=%-6s build=%7.1fms index=%6.1fMB heap=%6.1fMB ws=%6.1fMB private=%6.1fMB",
			result.N, result.Mode, result.BuildMS, result.IndexMB, result.HeapMB, result.WSMB, result.PrivateMB,
		)
		for _, query := range result.Queries {
			t.Logf(
				"  %-9s matches=%-9d p50=%6.2fms p95=%6.2fms result=%6.1fMB",
				query.Name, query.Matches, query.P50MS, query.P95MS, query.ResultMB,
			)
		}
	}
}

func runScaleProcess(t *testing.T, size int, mode string) scaleResult {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestScale$", "-test.timeout=45m")
	cmd.Env = append(os.Environ(),
		scaleEnv+"=1",
		"FILES_SCALE_CHILD=1",
		fmt.Sprintf("FILES_SCALE_N=%d", size),
		"FILES_SCALE_MODE="+mode,
	)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("scale child n=%d mode=%s: %v\n%s", size, mode, err, output)
	}
	for _, line := range strings.Split(string(output), "\n") {
		if !strings.HasPrefix(line, "SCALE_RESULT ") {
			continue
		}
		var result scaleResult
		if err := json.Unmarshal([]byte(strings.TrimPrefix(line, "SCALE_RESULT ")), &result); err != nil {
			t.Fatalf("decode scale result: %v\n%s", err, line)
		}
		return result
	}
	t.Fatalf("scale child n=%d mode=%s produced no result\n%s", size, mode, output)
	return scaleResult{}
}

func runScaleChild(t *testing.T) {
	size := envInt("FILES_SCALE_N", 0)
	if size <= 0 {
		t.Fatalf("invalid FILES_SCALE_N")
	}
	mode := os.Getenv("FILES_SCALE_MODE")
	if mode == "" {
		mode = "unique"
	}

	runtime.GC()
	debug.FreeOSMemory()
	runtime.GC()
	debug.FreeOSMemory()
	beforeMem, _ := readProcessMemory()
	beforeHeap := readHeap()

	raw := makeScaleRaw(size, mode)
	start := time.Now()
	index := Build(raw)
	build := time.Since(start)
	raw = nil

	runtime.GC()
	debug.FreeOSMemory()
	runtime.GC()
	debug.FreeOSMemory()
	afterMem, _ := readProcessMemory()
	afterHeap := readHeap()
	stats := index.Stats()

	// 搜索结果切片在索引内存测量之后分配，单独计入结果开销。
	dst := make([]Ref, 0, size)
	queryDefs := []struct {
		name  string
		query string
	}{
		{"prefix", "file_0001"},
		{"substring", "_012345_"},
		{"broad", "e"},
	}
	queries := make([]queryResult, 0, len(queryDefs))
	for _, def := range queryDefs {
		// 预热一次，避免把首次分配算进延迟。
		dst = index.SearchInto(def.query, dst[:0])
		matches := len(dst)
		durations := make([]time.Duration, 0, 5)
		for range 5 {
			start := time.Now()
			dst = index.SearchInto(def.query, dst[:0])
			durations = append(durations, time.Since(start))
			if len(dst) != matches {
				t.Fatalf("query %q returned %d then %d matches", def.query, matches, len(dst))
			}
		}
		queries = append(queries, queryResult{
			Name:     def.name,
			Query:    def.query,
			Matches:  matches,
			P50MS:    milliseconds(percentile(durations, 0.50)),
			P95MS:    milliseconds(percentile(durations, 0.95)),
			ResultMB: mb(int64(matches * 4)),
		})
	}
	runtime.KeepAlive(index)

	result := scaleResult{
		N:         size,
		Mode:      mode,
		BuildMS:   milliseconds(build),
		IndexMB:   mb(stats.TotalBytes),
		ArenaMB:   mb(int64(stats.ArenaBytes)),
		NamesMB:   mb(int64(stats.NamesBytes)),
		EntriesMB: mb(int64(stats.EntriesBytes)),
		BasesMB:   mb(int64(stats.BasesBytes)),
		RecordsMB: mb(int64(stats.RecordsBytes)),
		HeapMB:    mb(int64(afterHeap.HeapAlloc - beforeHeap.HeapAlloc)),
		WSMB:      mb(int64(afterMem.WorkingSet - beforeMem.WorkingSet)),
		PrivateMB: mb(int64(afterMem.PrivateBytes - beforeMem.PrivateBytes)),
		Queries:   queries,
	}
	payload, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("encode scale result: %v", err)
	}
	fmt.Printf("SCALE_RESULT %s\n", payload)
}

func makeScaleRaw(size int, mode string) []RawEntry {
	raw := make([]RawEntry, size)
	for i := range raw {
		id := size - 1 - i // 逆序，构建时必须真正排序
		name := fmt.Sprintf("file_%08d_report.txt", id)
		switch {
		case mode == "mixed" && i%3 == 0:
			name = "index.js"
		case mode == "mixedcase":
			name = fmt.Sprintf("File_%08d_Report.txt", id)
		}
		raw[i] = RawEntry{
			Name:   name,
			Parent: uint32(i / 512),
			Record: uint32(i + 16),
			Size:   uint32(i % 1_000_000),
			MTime:  uint32(1_700_000_000 + i%10_000),
			Flags:  uint16(i & 0x3),
		}
	}
	return raw
}

func readHeap() heapSnapshot {
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	return heapSnapshot{
		HeapAlloc: stats.HeapAlloc,
		HeapInuse: stats.HeapInuse,
		Sys:       stats.Sys,
	}
}

func percentile(values []time.Duration, p float64) time.Duration {
	if len(values) == 0 {
		return 0
	}
	sorted := append([]time.Duration(nil), values...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
	index := int(float64(len(sorted)-1) * p)
	return sorted[index]
}

func milliseconds(d time.Duration) float64 {
	return float64(d) / float64(time.Millisecond)
}

func mb(bytes int64) float64 {
	return float64(bytes) / (1024 * 1024)
}

func envInt(name string, fallback int) int {
	value := os.Getenv(name)
	if value == "" {
		return fallback
	}
	var parsed int
	if _, err := fmt.Sscanf(value, "%d", &parsed); err != nil {
		return fallback
	}
	return parsed
}
