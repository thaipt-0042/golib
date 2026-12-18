package catalog

import "cmp"

// Filter giữ lại phần tử thoả keep.
func Filter[T any](s []T, keep func(T) bool) []T {
	var out []T
	for _, v := range s {
		if keep(v) {
			out = append(out, v)
		}
	}
	return out
}

// Map biến mỗi phần tử T thành U.
func Map[T, U any](s []T, f func(T) U) []U {
	out := make([]U, 0, len(s))
	for _, v := range s {
		out = append(out, f(v))
	}
	return out
}

// MaxOf trả phần tử lớn nhất; slice rỗng trả (zero, false).
// Cần cmp.Ordered vì dùng toán tử > (comparable chỉ cho == và !=).
func MaxOf[T cmp.Ordered](s []T) (T, bool) {
	var zero T
	if len(s) == 0 {
		return zero, false
	}
	best := s[0]
	for _, v := range s[1:] {
		if v > best {
			best = v
		}
	}
	return best, true
}
