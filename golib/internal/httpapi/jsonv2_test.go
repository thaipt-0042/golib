package httpapi

import (
	jsonv1 "encoding/json"
	jsonv2 "encoding/json/v2"
	"strings"
	"testing"
	"time"
)

// TestV1vsV2 khẳng định các khác biệt chính giữa encoding/json (v1) và encoding/json/v2.
func TestV1vsV2(t *testing.T) {
	type Book struct {
		ID    int           `json:"id"`
		Title string        `json:"title"`
		Tags  []string      `json:"tags"`
		Year  int           `json:"year,omitempty"`
		Wait  time.Duration `json:"wait,omitempty"`
	}
	t.Run("khớp hoa thường", func(t *testing.T) {
		var b1, b2 Book
		jsonv1.Unmarshal([]byte(`{"ID":5}`), &b1) // v1: không phân biệt hoa thường
		jsonv2.Unmarshal([]byte(`{"ID":5}`), &b2) // v2: phân biệt
		if b1.ID != 5 || b2.ID != 0 {
			t.Errorf("v1 ID=%d (want 5), v2 ID=%d (want 0)", b1.ID, b2.ID)
		}
	})
	t.Run("slice nil", func(t *testing.T) {
		o1, _ := jsonv1.Marshal(Book{ID: 1})
		o2, _ := jsonv2.Marshal(Book{ID: 1})
		if !strings.Contains(string(o1), `"tags":null`) || !strings.Contains(string(o2), `"tags":[]`) {
			t.Errorf("v1 %s / v2 %s", o1, o2)
		}
	})
	t.Run("khoá trùng", func(t *testing.T) {
		var b Book
		e1 := jsonv1.Unmarshal([]byte(`{"id":1,"id":2}`), &b) // v1: lấy giá trị sau
		e2 := jsonv2.Unmarshal([]byte(`{"id":1,"id":2}`), &b) // v2: lỗi
		if e1 != nil || e2 == nil || !strings.Contains(e2.Error(), "duplicate object member name") {
			t.Errorf("v1 err=%v, v2 err=%v", e1, e2)
		}
	})
	t.Run("omitempty với số 0", func(t *testing.T) {
		o1, _ := jsonv1.Marshal(Book{ID: 1})
		o2, _ := jsonv2.Marshal(Book{ID: 1})
		// v1 bỏ year=0; v2 chỉ bỏ giá trị JSON rỗng ("" null [] {}) nên vẫn ghi "year":0
		if strings.Contains(string(o1), `"year"`) || !strings.Contains(string(o2), `"year":0`) {
			t.Errorf("v1 %s / v2 %s", o1, o2)
		}
	})
	t.Run("time.Duration", func(t *testing.T) {
		o1, e1 := jsonv1.Marshal(Book{Wait: time.Second})
		_, e2 := jsonv2.Marshal(Book{Wait: time.Second})
		// v1 ghi số nano giây; v2 từ chối vì Duration không có dạng mặc định
		if e1 != nil || !strings.Contains(string(o1), `"wait":1000000000`) || e2 == nil {
			t.Errorf("v1 %s %v / v2 err %v", o1, e1, e2)
		}
	})
	t.Run("DefaultOptionsV1 giống v1", func(t *testing.T) {
		v := Book{ID: 1, Wait: time.Second}
		o1, _ := jsonv1.Marshal(v)
		o2, err := jsonv2.Marshal(v, jsonv1.DefaultOptionsV1())
		if err != nil || string(o1) != string(o2) {
			t.Errorf("v1 %s / v2+DefaultOptionsV1 %s (%v)", o1, o2, err)
		}
	})
}
