package store

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/thaipt-0042/golib/internal/catalog"
)

func TestLoadSave(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "books.csv")

	books, err := LoadFile(path) // chưa có file: catalog rỗng
	if err != nil || len(books) != 0 {
		t.Fatalf("LoadFile(không có) = %v, %v", books, err)
	}
	want := []catalog.Book{
		{ID: 1, ISBN: "9786041000001", Title: "Dế Mèn, tập 1", Author: "Tô Hoài", Year: 1941, Copies: 2, Available: 2},
		{ID: 2, ISBN: "9786041000005", Title: "Go", Year: 2023, Genre: catalog.Tech, Copies: 1, Available: 0},
	}
	for _, save := range []func(string, []catalog.Book) error{SaveFileSimple, SaveFile} {
		if err := save(path, want); err != nil {
			t.Fatal(err)
		}
		got, err := LoadFile(path)
		if err != nil || !slices.Equal(got, want) {
			t.Fatalf("LoadFile = %v, %v; want %v", got, err, want)
		}
	}
	info, _ := os.Stat(path)
	if info.Mode().Perm() != 0o644 {
		t.Errorf("quyền = %v, want -rw-r--r--", info.Mode().Perm())
	}
}

func TestFindCSV(t *testing.T) {
	root := t.TempDir()
	for _, f := range []string{"a.csv", "kho/b.csv", ".cache/c.csv", "note.txt"} {
		p := filepath.Join(root, f)
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte("x"), 0o644)
	}
	files, err := FindCSV(root)
	if err != nil {
		t.Fatal(err)
	}
	for i := range files {
		files[i], _ = filepath.Rel(root, files[i])
	}
	if !slices.Equal(files, []string{"a.csv", "kho/b.csv"}) {
		t.Errorf("FindCSV = %v", files)
	}
}

func TestWriteReport(t *testing.T) {
	path := filepath.Join(t.TempDir(), "report.txt")
	books := []catalog.Book{{Title: "A", Copies: 1}, {Title: "B", Copies: 2, Available: 1}}
	if err := WriteReport(path, books); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(path)
	if n := strings.Count(string(b), "\n"); n != len(books) {
		t.Errorf("report có %d dòng, want %d", n, len(books))
	}
}

// Ghi nguyên tử thất bại: file cũ giữ nguyên, không còn file .tmp-*.
func TestWriteFileAtomicFailure(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "books.csv")
	os.WriteFile(path, []byte("cũ\n"), 0o644)

	if err := WriteFileAtomic(filepath.Join(dir, "khong-co", "books.csv"), []byte("mới")); err == nil {
		t.Error("ghi vào thư mục không tồn tại: want lỗi")
	}

	if os.Geteuid() == 0 {
		t.Log("đang chạy bằng root: bỏ qua ca thư mục chỉ đọc (root ghi được mọi thư mục)")
	} else {
		os.Chmod(dir, 0o555) // thư mục chỉ đọc
		err := WriteFileAtomic(path, []byte("mới"))
		os.Chmod(dir, 0o755)
		if err == nil {
			t.Error("ghi vào thư mục chỉ đọc: want lỗi")
		}
		t.Logf("thư mục chỉ đọc: %v", err)
	}

	entries, _ := os.ReadDir(dir)
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	if !slices.Equal(names, []string{"books.csv"}) {
		t.Errorf("thư mục còn %v, want chỉ [books.csv]", names)
	}
	if b, _ := os.ReadFile(path); string(b) != "cũ\n" {
		t.Errorf("file cũ bị đổi: %q", b)
	}
}

func TestInitData(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "data")
	path, err := InitData(dir)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(path)
	if n := strings.Count(string(b), "\n"); n != 6 {
		t.Errorf("books.csv có %d dòng, want 6", n)
	}
	if _, err := InitData(dir); err != ErrDataExists {
		t.Errorf("lần 2: err = %v, want ErrDataExists", err)
	}
}
