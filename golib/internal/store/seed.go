package store

import (
	"embed"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

//go:embed seed
var seedFS embed.FS // cả thư mục -> embed.FS (chỉ đọc), nằm sẵn trong binary

// ErrDataExists báo data/books.csv đã có, không ghi đè.
var ErrDataExists = errors.New("đã tồn tại")

// InitData tạo dataDir/books.csv từ dữ liệu mẫu nhúng; file đã có thì không ghi đè.
func InitData(dataDir string) (path string, err error) {
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return "", err
	}
	path = filepath.Join(dataDir, "books.csv")
	out, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, fs.ErrExist) {
		return path, ErrDataExists
	}
	if err != nil {
		return path, err
	}
	defer func() {
		if cerr := out.Close(); cerr != nil && err == nil {
			err = cerr
		}
	}()
	in, err := seedFS.Open("seed/books.csv")
	if err != nil {
		return path, err
	}
	defer in.Close()
	_, err = io.Copy(out, in)
	return path, err
}
