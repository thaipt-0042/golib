// Package isbn kiểm tra mã ISBN.
package isbn

// Valid trả về true khi s gồm đúng 13 chữ số (0–9).
func Valid(s string) bool {
	if len(s) != 13 {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
