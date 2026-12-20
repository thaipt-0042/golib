package catalog

import (
	"errors"
	"strings"
)

// Validate kiểm tra dữ liệu sách, gom mọi lỗi bằng errors.Join.
func (b Book) Validate() error {
	var errs []error
	if len(b.ISBN) != 13 {
		errs = append(errs, &ValidationError{"ISBN", "must have 13 digits"})
	}
	if strings.TrimSpace(b.Title) == "" {
		errs = append(errs, &ValidationError{"Title", "is empty"})
	}
	if b.Copies < 1 {
		errs = append(errs, &ValidationError{"Copies", "must be >= 1"})
	}
	if b.Available < 0 || b.Available > b.Copies {
		errs = append(errs, &ValidationError{"Available", "must be in [0, Copies]"})
	}
	return errors.Join(errs...) // nil nếu errs rỗng
}
