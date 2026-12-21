package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/thaipt-0042/golib/internal/store"
)

func main() {
	if len(os.Args) > 1 && runOnce(os.Args[1], os.Args[2:]) {
		return
	}
	a, err := loadApp(filepath.Join(dataDir, "books.csv"))
	if err != nil {
		fmt.Fprintln(os.Stderr, "nạp catalog:", err)
		os.Exit(1)
	}
	fmt.Println("GoLib v0.10")
	sc := bufio.NewScanner(os.Stdin)
loop:
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) == 0 {
			continue
		}
		switch cmd, args := fields[0], fields[1:]; cmd {
		case "list":
			a.list()
		case "add":
			a.add(args)
		case "report":
			a.report()
		case "import":
			if len(args) != 1 {
				fmt.Println("cú pháp: import <thư mục hoặc file trong data/>")
				break
			}
			if err := a.importCmd(args[0]); err != nil {
				fmt.Println("lỗi nhập:", err)
			}
		case "borrow", "return":
			bookID, memberID, err := parseIDs(args)
			if err != nil {
				fmt.Println(err)
				break
			}
			a.loan(cmd, bookID, memberID)
		case "quit":
			break loop
		default:
			fmt.Printf("lệnh không hợp lệ: %q\n", cmd)
		}
	}
	if err := sc.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "lỗi đọc:", err)
	}
	if err := a.save(); err != nil { // lưu khi thoát (quit hoặc hết input)
		fmt.Fprintln(os.Stderr, "lưu catalog:", err)
		os.Exit(1)
	}
	fmt.Println("đã lưu", a.path, "- tạm biệt")
}

// runOnce xử lý lệnh truyền qua đối số (golib init, golib import data/import, ...).
func runOnce(cmd string, args []string) bool {
	switch cmd {
	case "init":
		path, err := store.InitData(dataDir)
		switch {
		case errors.Is(err, store.ErrDataExists):
			fmt.Println(path, "đã tồn tại, bỏ qua")
		case err != nil:
			fmt.Fprintln(os.Stderr, "init:", err)
			os.Exit(1)
		default:
			fmt.Println("đã tạo", path, "từ dữ liệu mẫu")
		}
	case "import":
		if len(args) != 1 {
			fmt.Fprintln(os.Stderr, "cú pháp: golib import <thư mục hoặc file trong data/>")
			os.Exit(2)
		}
		a, err := loadApp(filepath.Join(dataDir, "books.csv"))
		if err == nil {
			err = a.importCmd(args[0])
		}
		if err == nil {
			err = a.save()
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "lỗi nhập:", err)
			os.Exit(1)
		}
	case "import-sim": // Bài 9: nhập giả lập đồng thời (đổi tên từ "import")
		runImport(args)
	case "channels":
		runChannels()
	case "pipeline":
		runPipeline()
	case "demo":
		demo()
	default:
		return false
	}
	return true
}

func parseIDs(args []string) (bookID, memberID int, err error) {
	if len(args) < 1 {
		return 0, 0, errors.New("cú pháp: borrow|return <bookID> [memberID]")
	}
	memberID = 1
	bookID, err1 := strconv.Atoi(args[0])
	var err2 error
	if len(args) > 1 {
		memberID, err2 = strconv.Atoi(args[1])
	}
	if err := errors.Join(err1, err2); err != nil {
		return 0, 0, fmt.Errorf("ID không hợp lệ: %w", err)
	}
	return bookID, memberID, nil
}
