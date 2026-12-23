package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/thaipt-0042/golib/internal/catalog"
)

const maxBody = 1 << 20 // 1 MiB

// apiError mang mã HTTP cho lỗi phía client.
type apiError struct {
	Status int
	Msg    string
}

func (e *apiError) Error() string { return e.Msg }

// errorBody là dạng lỗi chung; fields chỉ có khi lỗi kiểm tra dữ liệu (422).
type errorBody struct {
	Error  string            `json:"error"`
	Fields map[string]string `json:"fields,omitempty"`
}

// decodeJSON đọc đúng MỘT đối tượng JSON: kiểm Content-Type, giới hạn 1 MiB, cấm khoá lạ.
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	if err := checkContentType(r); err != nil {
		return err
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return badJSON(err)
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return &apiError{http.StatusBadRequest, "body chỉ được chứa một đối tượng JSON"}
	}
	return nil
}

func checkContentType(r *http.Request) error {
	mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mt != "application/json" {
		return &apiError{http.StatusUnsupportedMediaType, "Content-Type phải là application/json"}
	}
	return nil
}

// badJSON ánh xạ lỗi giải mã v1 sang mã HTTP.
func badJSON(err error) *apiError {
	var syn *json.SyntaxError
	var typ *json.UnmarshalTypeError
	var big *http.MaxBytesError
	var de *DateError
	switch {
	case errors.As(err, &big):
		return &apiError{http.StatusRequestEntityTooLarge, fmt.Sprintf("body vượt quá %d byte", big.Limit)}
	case errors.As(err, &de):
		return &apiError{http.StatusUnprocessableEntity, de.Error()}
	case errors.As(err, &syn):
		return &apiError{http.StatusBadRequest, fmt.Sprintf("JSON sai cú pháp ở byte %d", syn.Offset)}
	case errors.As(err, &typ):
		return &apiError{http.StatusBadRequest, fmt.Sprintf("trường %q sai kiểu dữ liệu", typ.Field)}
	case errors.Is(err, io.EOF):
		return &apiError{http.StatusBadRequest, "body rỗng"}
	default: // khoá lạ, JSON bị cắt, lỗi từ UnmarshalJSON...
		return &apiError{http.StatusBadRequest, "JSON không hợp lệ: " + err.Error()}
	}
}

// writeJSON marshal trước rồi mới ghi header: lỗi marshal vẫn kịp trả 500.
func writeJSON(w http.ResponseWriter, status int, v any) {
	data, err := json.Marshal(v)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"internal error"}` + "\n"))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(append(data, '\n'))
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, errorBody{Error: msg})
}

// writeErr: *apiError -> mã của nó, lỗi khác -> 500.
func writeErr(w http.ResponseWriter, err error) {
	var ae *apiError
	if errors.As(err, &ae) {
		writeError(w, ae.Status, ae.Msg)
		return
	}
	writeError(w, http.StatusInternalServerError, "internal error")
}

// createBookReq là DTO của POST /books: không có ID, Available.
type createBookReq struct {
	ISBN   string        `json:"isbn"`
	Title  string        `json:"title"`
	Author string        `json:"author"`
	Year   int           `json:"year"`
	Genre  catalog.Genre `json:"genre"`
	Copies int           `json:"copies"`
}

var isbn13 = regexp.MustCompile(`^[0-9]{13}$`)

// validate trả lỗi theo từng trường (rỗng = hợp lệ).
func (in createBookReq) validate() map[string]string {
	errs := map[string]string{}
	if !isbn13.MatchString(in.ISBN) {
		errs["isbn"] = "phải gồm đúng 13 chữ số"
	}
	if strings.TrimSpace(in.Title) == "" {
		errs["title"] = "không được rỗng"
	}
	if in.Copies < 1 {
		errs["copies"] = "phải lớn hơn hoặc bằng 1"
	}
	return errs
}

func (in createBookReq) toBook() catalog.Book {
	return catalog.Book{ISBN: in.ISBN, Title: strings.TrimSpace(in.Title), Author: in.Author,
		Year: in.Year, Genre: in.Genre, Copies: in.Copies, Available: in.Copies}
}

// Date là ngày không có giờ, JSON dạng "2026-10-22".
type Date time.Time

// DateError báo chuỗi ngày sai định dạng (API trả 422).
type DateError struct{ Value string }

func (e *DateError) Error() string {
	return fmt.Sprintf("ngày %q không hợp lệ: ngày phải có dạng YYYY-MM-DD", e.Value)
}

func (d Date) MarshalJSON() ([]byte, error) {
	return json.Marshal(time.Time(d).Format(time.DateOnly))
}

func (d *Date) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return fmt.Errorf("ngày phải là chuỗi: %w", err)
	}
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		return &DateError{Value: s}
	}
	*d = Date(t)
	return nil
}

// LoanJSON là dạng phiếu mượn trả ra API.
type LoanJSON struct {
	ID         int        `json:"id"`
	BookID     int        `json:"book_id"`
	MemberID   int        `json:"member_id"`
	BorrowedAt time.Time  `json:"borrowed_at"` // RFC 3339
	DueAt      Date       `json:"due_at"`
	ReturnedAt *time.Time `json:"returned_at,omitempty"`
}

func toLoanJSON(l catalog.Loan) LoanJSON {
	return LoanJSON{ID: l.ID, BookID: l.BookID, MemberID: l.MemberID,
		BorrowedAt: l.BorrowedAt, DueAt: Date(l.DueAt), ReturnedAt: l.ReturnedAt}
}

// Event là phong bì sự kiện: data giữ nguyên, giải mã theo type.
type Event struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
}

// handleEvent xử lý book.created và loan.returned; loại lạ trả lỗi.
func handleEvent(ev Event) (string, error) {
	switch ev.Type {
	case "book.created":
		var b catalog.Book
		if err := json.Unmarshal(ev.Data, &b); err != nil {
			return "", err
		}
		return "sách mới: " + b.Title, nil
	case "loan.returned":
		var p struct {
			LoanID     int   `json:"loan_id"`
			ReturnedOn *Date `json:"returned_on,omitempty"`
		}
		if err := json.Unmarshal(ev.Data, &p); err != nil {
			return "", err
		}
		if p.ReturnedOn != nil {
			return fmt.Sprintf("trả phiếu %d ngày %s", p.LoanID, time.Time(*p.ReturnedOn).Format("02/01/2006")), nil
		}
		return fmt.Sprintf("trả phiếu %d", p.LoanID), nil
	default:
		return "", &apiError{http.StatusUnprocessableEntity, fmt.Sprintf("loại event lạ: %q", ev.Type)}
	}
}

func (a *API) postEvent(w http.ResponseWriter, r *http.Request) {
	var ev Event
	if err := a.decode(w, r, &ev); err != nil {
		writeErr(w, err)
		return
	}
	res, err := handleEvent(ev)
	if err != nil {
		var ae *apiError
		if !errors.As(err, &ae) {
			err = badJSON(err) // data sai: DateError -> 422, còn lại 400
		}
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"result": res})
}
