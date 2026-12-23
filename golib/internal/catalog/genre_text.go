package catalog

import (
	"fmt"
	"slices"
)

var genreNames = []string{"fiction", "science", "history", "tech"}

// MarshalText: JSON (và mọi encoder dùng TextMarshaler) ghi Genre dạng chuỗi.
func (g Genre) MarshalText() ([]byte, error) {
	if g < 0 || int(g) >= len(genreNames) {
		return nil, fmt.Errorf("genre không hợp lệ: %d", int(g))
	}
	return []byte(genreNames[g]), nil
}

// UnmarshalText đọc lại chuỗi fiction|science|history|tech.
func (g *Genre) UnmarshalText(b []byte) error {
	i := slices.Index(genreNames, string(b))
	if i < 0 {
		return fmt.Errorf("genre %q không hợp lệ", b)
	}
	*g = Genre(i)
	return nil
}
