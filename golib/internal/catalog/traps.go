package catalog

// validateBad là BẪY nil có kiểu: verr có kiểu *ValidationError, khi gán vào
// error thì interface = (*ValidationError, nil) nên khác nil dù không có lỗi.
func validateBad(b Book) error {
	var verr *ValidationError
	if b.Title == "" {
		verr = &ValidationError{"Title", "is empty"}
	}
	return verr
}

// validateOK trả nil tường minh khi không có lỗi.
func validateOK(b Book) error {
	if b.Title == "" {
		return &ValidationError{"Title", "is empty"}
	}
	return nil
}
