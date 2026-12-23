package httpapi

import (
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"net/http"
)

// decodeJSONv2 giống decodeJSON nhưng dùng encoding/json/v2 (cần go >= 1.27 trong go.mod).
// Giữ nguyên bảng mã: 415 Content-Type, 413 quá lớn, 400 cú pháp/kiểu/khoá lạ, 422 ngày sai.
func decodeJSONv2(w http.ResponseWriter, r *http.Request, dst any) error {
	if err := checkContentType(r); err != nil {
		return err
	}
	body := http.MaxBytesReader(w, r.Body, maxBody)
	// UnmarshalRead đọc tới EOF: dữ liệu thừa sau đối tượng JSON cũng là lỗi.
	err := jsonv2.UnmarshalRead(body, dst, jsonv2.RejectUnknownMembers(true))
	if err == nil {
		return nil
	}
	var big *http.MaxBytesError
	var syn *jsontext.SyntacticError
	var sem *jsonv2.SemanticError
	var de *DateError
	switch {
	case errors.As(err, &big):
		return &apiError{http.StatusRequestEntityTooLarge, fmt.Sprintf("body vượt quá %d byte", big.Limit)}
	case errors.As(err, &de):
		return &apiError{http.StatusUnprocessableEntity, de.Error()}
	case errors.As(err, &syn):
		return &apiError{http.StatusBadRequest, fmt.Sprintf("JSON sai cú pháp ở byte %d", syn.ByteOffset)}
	case errors.As(err, &sem):
		return &apiError{http.StatusBadRequest, "JSON không hợp lệ: " + sem.Error()}
	default:
		return &apiError{http.StatusBadRequest, "JSON không hợp lệ: " + err.Error()}
	}
}
