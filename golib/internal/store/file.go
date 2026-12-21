package store

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/thaipt-0042/golib/internal/catalog"
)

// LoadFile đọc catalog từ file CSV; file chưa tồn tại thì trả catalog rỗng.
func LoadFile(path string) ([]catalog.Book, error) {
	f, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil // chưa có file: catalog rỗng, không phải lỗi
	}
	if err != nil {
		return nil, err
	}
	defer f.Close() // chỉ đọc: lỗi Close không làm mất dữ liệu
	books, err := ReadBooks(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return books, nil
}

// SaveFileSimple là bản đơn giản: os.Create và trả cả lỗi của Close (named result).
func SaveFileSimple(path string, books []catalog.Book) (err error) {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := f.Close(); cerr != nil && err == nil {
			err = cerr // Close lỗi = dữ liệu có thể chưa ghi xong
		}
	}()
	return WriteBooks(f, books)
}

// SaveFile ghi nguyên tử: tắt máy giữa chừng thì file cũ vẫn nguyên vẹn.
func SaveFile(path string, books []catalog.Book) error {
	var buf bytes.Buffer
	if err := WriteBooks(&buf, books); err != nil {
		return err
	}
	return WriteFileAtomic(path, buf.Bytes())
}

// WriteFileAtomic ghi ra file tạm cùng thư mục, Sync, rồi Rename đè lên file đích.
func WriteFileAtomic(path string, data []byte) (err error) {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil { // có lỗi: dọn file tạm, file cũ còn nguyên
			tmp.Close()
			os.Remove(tmp.Name())
		}
	}()
	if _, err = tmp.Write(data); err != nil {
		return err
	}
	if err = tmp.Chmod(0o644); err != nil { // CreateTemp tạo 0o600
		return err
	}
	if err = tmp.Sync(); err != nil { // ép dữ liệu xuống đĩa
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path) // thay thế trong một bước
}

// WriteReport ghi báo cáo tồn kho, mỗi sách một dòng; trả cả lỗi Flush lẫn Close.
func WriteReport(path string, books []catalog.Book) (err error) {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := f.Close(); cerr != nil && err == nil {
			err = cerr
		}
	}()
	w := bufio.NewWriter(f) // gom nhiều lần ghi nhỏ
	for _, b := range books {
		fmt.Fprintf(w, "%-28s %d/%d\n", b.Title, b.Available, b.Copies)
	}
	return w.Flush() // quên Flush = file thiếu phần cuối hoặc rỗng
}

// CopyFile sao lưu src sang dst mà không nạp cả file vào RAM.
func CopyFile(dst, src string) (n int64, err error) {
	in, err := os.Open(src)
	if err != nil {
		return 0, err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return 0, err
	}
	defer func() {
		if cerr := out.Close(); cerr != nil && err == nil {
			err = cerr
		}
	}()
	return io.Copy(out, in)
}

// FindCSV tìm mọi file .csv trong cây thư mục, bỏ qua thư mục ẩn.
func FindCSV(root string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && path != root && d.Name()[0] == '.' {
			return filepath.SkipDir // bỏ cả nhánh (.git, .cache, ...)
		}
		if !d.IsDir() && filepath.Ext(path) == ".csv" {
			files = append(files, path)
		}
		return nil
	})
	return files, err
}
