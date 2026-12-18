// Package store chứa các kho lưu trữ dữ liệu của GoLib.
package store

// Repo lưu giá trị V theo khoá K trong bộ nhớ.
type Repo[K comparable, V any] struct {
	items map[K]V
}

// NewRepo tạo kho rỗng.
func NewRepo[K comparable, V any]() *Repo[K, V] {
	return &Repo[K, V]{items: make(map[K]V)}
}

// Put thêm hoặc ghi đè giá trị cho khoá k.
func (r *Repo[K, V]) Put(k K, v V) { r.items[k] = v }

// Get trả (giá trị, true); không có khoá thì trả (zero của V, false).
func (r *Repo[K, V]) Get(k K) (V, bool) {
	v, ok := r.items[k]
	return v, ok
}

// Delete xoá khoá k (không có thì bỏ qua).
func (r *Repo[K, V]) Delete(k K) { delete(r.items, k) }

// Len trả số phần tử.
func (r *Repo[K, V]) Len() int { return len(r.items) }
