package catalog

// VND là số tiền tính bằng đồng.
type VND int

// Number chấp nhận mọi kiểu có kiểu nền int, int64 hoặc float64.
// Dấu ~ cho phép cả kiểu định nghĩa mới như VND (kiểu nền int).
type Number interface {
	~int | ~int64 | ~float64
}

// Sum cộng các số; kết quả giữ đúng kiểu T của người gọi.
func Sum[T Number](xs ...T) T {
	var total T
	for _, x := range xs {
		total += x
	}
	return total
}
