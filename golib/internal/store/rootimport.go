package store

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"strings"

	"github.com/thaipt-0042/golib/internal/catalog"
)

// ImportResult là kết quả một lần nhập.
type ImportResult struct {
	Books []catalog.Book
	Files []string // các file đã nhập (đường dẫn trong data/)
}

// ImportFromRoot nhập sách từ `name` (file hoặc thư mục) NẰM TRONG dataDir.
// Mọi thao tác đi qua os.Root: "../go.mod" hay symlink trỏ ra ngoài đều bị chặn
// (path escapes from parent). Mỗi file nhập thành công được sao lưu sang backup/.
func ImportFromRoot(dataDir, name string) (res ImportResult, err error) {
	root, err := os.OpenRoot(dataDir)
	if err != nil {
		return res, err
	}
	defer root.Close()

	name = path.Clean(strings.TrimPrefix(name, dataDir+"/")) // "data/import" -> "import"
	info, err := root.Stat(name)
	if err != nil {
		return res, err
	}
	files := []string{name}
	if info.IsDir() {
		if files, err = findCSVFS(root.FS(), name); err != nil {
			return res, err
		}
	}
	if err := root.MkdirAll("backup", 0o755); err != nil {
		return res, err
	}
	for _, f := range files {
		books, err := readOne(root, f) // mỗi file một hàm: defer Close chạy sau từng file
		if err != nil {
			return res, fmt.Errorf("%s: %w", f, err)
		}
		if err := copyInRoot(root, "backup/"+path.Base(f), f); err != nil {
			return res, fmt.Errorf("sao lưu %s: %w", f, err)
		}
		res.Books = append(res.Books, books...)
		res.Files = append(res.Files, f)
	}
	return res, nil
}

func readOne(root *os.Root, name string) ([]catalog.Book, error) {
	f, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return ReadBooks(f)
}

func copyInRoot(root *os.Root, dst, src string) (err error) {
	in, err := root.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := root.Create(dst)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := out.Close(); cerr != nil && err == nil {
			err = cerr
		}
	}()
	_, err = io.Copy(out, in)
	return err
}

// findCSVFS giống FindCSV nhưng đi trên fs.FS (ở đây là root.FS()).
func findCSVFS(fsys fs.FS, dir string) ([]string, error) {
	var files []string
	err := fs.WalkDir(fsys, dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && p != dir && strings.HasPrefix(d.Name(), ".") {
			return fs.SkipDir
		}
		if !d.IsDir() && path.Ext(p) == ".csv" {
			files = append(files, p)
		}
		return nil
	})
	return files, err
}

// MergeBooks gộp sách vào kho: trùng ISBN thì cộng Copies/Available, khác thì thêm mới.
func MergeBooks(st *MemoryStore, books []catalog.Book) {
	byISBN := map[string]catalog.Book{}
	for _, b := range st.List() {
		byISBN[b.ISBN] = b
	}
	for _, b := range books {
		if old, ok := byISBN[b.ISBN]; ok {
			old.Copies += b.Copies
			old.Available += b.Available
			st.Update(old)
			byISBN[b.ISBN] = old
			continue
		}
		b.ID = 0 // cấp ID mới trong kho
		b.ID = st.Add(b)
		byISBN[b.ISBN] = b
	}
}
