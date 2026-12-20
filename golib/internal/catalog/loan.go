package catalog

import "time"

// Loan là một phiếu mượn.
type Loan struct {
	ID         int
	BookID     int
	MemberID   int
	BorrowedAt time.Time
	DueAt      time.Time
	ReturnedAt *time.Time // nil: chưa trả
}

// IsReturned cho biết phiếu đã trả chưa.
func (l Loan) IsReturned() bool { return l.ReturnedAt != nil }

// MarkReturned ghi nhận thời điểm trả (pointer receiver vì sửa phiếu).
func (l *Loan) MarkReturned(t time.Time) { l.ReturnedAt = &t }
