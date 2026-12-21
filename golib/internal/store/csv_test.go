package store

import (
	"bytes"
	"strings"
	"testing"
)

const goodCSV = `id,isbn,title,author,year,genre,copies,available
1,9786041000001,Dế Mèn phiêu lưu ký,Tô Hoài,1941,Fiction,2,2
2,9786041000003,"Số Đỏ, bản đặc biệt",Vũ Trọng Phụng,1936,Fiction,3,1
3,9780134190440,The Go Programming Language,"Donovan, Kernighan",2015,Tech,2,1
`

func TestCSV(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		wantN   int
		wantErr string
	}{
		{"hợp lệ, tên có dấu phẩy", goodCSV, 3, ""},
		{"thiếu cột", "id,isbn,title,author,year,genre,copies,available\n1,978,Go,A,2015,Tech,2\n", 0, "wrong number of fields"},
		{"năm không phải số ở dòng 4", goodCSV[:strings.Index(goodCSV, "3,978")] + "3,9780134190440,Go,A,abc,Tech,2,1\n", 0, "dòng 4"},
		{"thể loại lạ", "id,isbn,title,author,year,genre,copies,available\n1,978,Go,A,2015,Poetry,2,1\n", 0, `thể loại "Poetry" không hợp lệ`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			books, err := ReadBooks(strings.NewReader(tc.in))
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("err = %v, want chứa %q", err, tc.wantErr)
				}
				t.Logf("lỗi: %v", err)
				return
			}
			if err != nil || len(books) != tc.wantN {
				t.Fatalf("ReadBooks = %d sách, %v", len(books), err)
			}
			if books[1].Title != "Số Đỏ, bản đặc biệt" {
				t.Errorf("tên có dấu phẩy = %q", books[1].Title)
			}
		})
	}
}

func TestCSVRoundTrip(t *testing.T) {
	books, err := ReadBooks(strings.NewReader(goodCSV))
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := WriteBooks(&buf, books); err != nil {
		t.Fatal(err)
	}
	if buf.String() != goodCSV {
		t.Errorf("round-trip khác:\n%s\nwant:\n%s", buf.String(), goodCSV)
	}
}
