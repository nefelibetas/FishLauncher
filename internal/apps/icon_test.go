package apps

import (
	"bytes"
	"image"
	"image/png"
	"sync/atomic"
	"testing"
	"time"
)

// TestIconExtractionIsPaced 确保一次结果变化只启动一个图标读取，按轮次
// 铺开，避免 FileIcon 连续回主线程造成卡顿。
func TestIconExtractionIsPaced(t *testing.T) {
	var buffer bytes.Buffer
	if err := png.Encode(&buffer, image.NewRGBA(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatal(err)
	}
	pngData := buffer.Bytes()

	posts := make(chan func(), 64)
	catalog := New(nil, nil)
	catalog.post = func(fn func()) { posts <- fn }

	var inFlight, maxInFlight, started int32
	catalog.iconFile = func(string, int) ([]byte, error) {
		now := atomic.AddInt32(&inFlight, 1)
		defer atomic.AddInt32(&inFlight, -1)
		for {
			old := atomic.LoadInt32(&maxInFlight)
			if now <= old || atomic.CompareAndSwapInt32(&maxInFlight, old, now) {
				break
			}
		}
		atomic.AddInt32(&started, 1)
		time.Sleep(10 * time.Millisecond)
		return pngData, nil
	}

	for _, path := range []string{"a", "b", "c"} {
		catalog.Icon(path)
	}

	deadline := time.NewTimer(3 * time.Second)
	defer deadline.Stop()
	for atomic.LoadInt32(&started) < 3 || len(catalog.done) < 3 {
		select {
		case fn := <-posts:
			fn()
		case <-deadline.C:
			t.Fatalf("icons not finished: started=%d done=%d", atomic.LoadInt32(&started), len(catalog.done))
		}
	}
	if got := atomic.LoadInt32(&maxInFlight); got != 1 {
		t.Fatalf("max concurrent icon reads = %d, want 1", got)
	}
	if len(catalog.loading) != 0 {
		t.Fatalf("loading = %v", catalog.loading)
	}
}
