package importer

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestPipeline(t *testing.T) {
	books := RunPipeline(context.Background(), 3, "1;Go;2015", "hỏng", "2;Rust;2018", "3;C;1978")
	var titles []string
	for _, b := range books {
		titles = append(titles, b.Title)
	}
	slices.Sort(titles)
	if !slices.Equal(titles, []string{"C", "Go", "Rust"}) {
		t.Fatalf("titles = %v", titles)
	}
}

func TestFetchSourceTimeout(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	if _, err := FetchSource(ctx, "kho-a", 50*time.Millisecond); err != nil {
		t.Fatalf("kho-a: %v", err)
	}
	_, err := FetchSource(ctx, "kho-c", 300*time.Millisecond)
	if !errors.Is(err, context.DeadlineExceeded) || err.Error() != "fetch kho-c: context deadline exceeded" {
		t.Fatalf("kho-c: err = %v", err)
	}
}

// TestGroup: 3 nguồn (10ms, 20ms lỗi, 1 giờ); Wait trả lỗi kho-b sau dưới 100ms thật.
func TestGroup(t *testing.T) {
	start := time.Now()
	st := NewSafeStore()
	err := ImportSources(context.Background(), st, map[string]time.Duration{
		"kho-a": 10 * time.Millisecond,
		"kho-b": 20 * time.Millisecond,
		"kho-c": time.Hour,
	}, "kho-b")
	elapsed := time.Since(start)
	t.Logf("Wait() = %v sau %v, kho có %d sách", err, elapsed, st.Len())
	if err == nil || !strings.Contains(err.Error(), "kho-b: checksum mismatch") {
		t.Fatalf("err = %v", err)
	}
	if elapsed >= 100*time.Millisecond {
		t.Fatalf("mất %v, want < 100ms", elapsed)
	}
	if st.Len() != 1 { // chỉ kho-a kịp đẩy sách
		t.Errorf("st.Len() = %d, want 1", st.Len())
	}
}
