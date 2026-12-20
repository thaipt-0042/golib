package catalog

import (
	"errors"
	"testing"
)

func TestValidate(t *testing.T) {
	err := Book{ISBN: "123", Copies: 1, Available: 2}.Validate()
	want := "ISBN: must have 13 digits\nTitle: is empty\nAvailable: must be in [0, Copies]"
	if err == nil || err.Error() != want {
		t.Fatalf("Validate() = %q, want %q", err, want)
	}
	if ve, ok := errors.AsType[*ValidationError](err); !ok || ve.Field != "ISBN" {
		t.Errorf("lỗi con đầu tiên = %+v, %t; want ISBN", ve, ok)
	}
	ok := Book{ISBN: "9786041234567", Title: "Go", Copies: 1, Available: 1}.Validate() == nil
	if !ok {
		t.Error("sách hợp lệ nhưng Validate() != nil")
	}
}

// Test bảo vệ bẫy nil có kiểu.
func TestValidateOKReturnsNil(t *testing.T) {
	valid := Book{Title: "Go"}
	if err := validateOK(valid); err != nil {
		t.Errorf("validateOK(hợp lệ) = %v, want nil", err)
	}
	if err := validateOK(Book{}); err == nil {
		t.Error("validateOK(thiếu Title) = nil, want lỗi")
	}
	// Ghi lại hành vi của bản lỗi để không ai "dùng lại" nó.
	if validateBad(valid) == nil {
		t.Error("validateBad đáng lẽ trả error khác nil (bẫy nil có kiểu)")
	}
}
