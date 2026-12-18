package catalog

// List là slice generic có method. Generic method (method có tham số kiểu
// riêng) cần dòng go >= 1.27 trong go.mod.
type List[E any] []E

// Map: E thuộc receiver, F là tham số kiểu riêng của method.
func (l List[E]) Map[F any](f func(E) F) List[F] {
	out := make(List[F], len(l))
	for i, x := range l {
		out[i] = f(x)
	}
	return out
}

// Filter là method thường (không có tham số kiểu riêng).
func (l List[E]) Filter(keep func(E) bool) List[E] {
	var out List[E]
	for _, x := range l {
		if keep(x) {
			out = append(out, x)
		}
	}
	return out
}
