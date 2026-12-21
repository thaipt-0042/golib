package importer

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
)

func TestImportAll(t *testing.T) {
	var lines []string
	for i := range 1000 { // 1000 dòng, chỉ 900 ISBN khác nhau
		lines = append(lines, fmt.Sprintf("%013d;Book %d;2020", i%900, i))
	}
	lines = append(lines, "hỏng", "x;y;abc") // 2 dòng lỗi
	st := NewSafeStore()
	added, bad := ImportAll(lines, 8, st)
	if added != 900 || bad != 2 || st.Len() != 900 {
		t.Fatalf("added=%d bad=%d len=%d", added, bad, st.Len())
	}
	t.Logf("added=%d bad=%d", added, bad)
}

// TestCounterRace: bản sửa dùng atomic.Int64.
// Bản lỗi (var n int; wg.Go(func() { n++ })) cho WARNING: DATA RACE khi chạy -race.
func TestCounterRace(t *testing.T) {
	var n atomic.Int64
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() { n.Add(1) })
	}
	wg.Wait()
	if n.Load() != 100 {
		t.Fatalf("n = %d, want 100", n.Load())
	}
}
