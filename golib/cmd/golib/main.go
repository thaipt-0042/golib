package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/thaipt-0042/golib/internal/apiclient"
	"github.com/thaipt-0042/golib/internal/catalog"
	"github.com/thaipt-0042/golib/internal/remind"
	"github.com/thaipt-0042/golib/internal/store"
)

func main() {
	// Log dạng time=... level=INFO msg=... ra stderr (Bài 11).
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, nil)))

	fs := flag.NewFlagSet("golib", flag.ExitOnError)
	remindEvery := fs.String("remind-every", "", "chu kỳ nhắc hạn, ví dụ 2s, 1h (rỗng = tắt)")
	fs.Parse(os.Args[1:])
	if fs.NArg() > 0 && runOnce(fs.Arg(0), fs.Args()[1:]) {
		return
	}

	a, err := loadApp(filepath.Join(dataDir, "books.csv"))
	if err != nil {
		fmt.Fprintln(os.Stderr, "nạp catalog:", err)
		os.Exit(1)
	}
	// Ctrl+C huỷ ctx: vòng nhắc hạn dừng, menu lưu dữ liệu rồi thoát.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if *remindEvery != "" {
		every, err := time.ParseDuration(*remindEvery)
		if err != nil || every <= 0 {
			fmt.Fprintln(os.Stderr, "--remind-every không hợp lệ:", *remindEvery)
			os.Exit(2)
		}
		go remind.Loop(ctx, every, a.remindCheck)
	}

	fmt.Println("GoLib v0.11")
	lines := make(chan string)
	go func() { // đọc stdin ở goroutine riêng để select được với ctx
		defer close(lines)
		sc := bufio.NewScanner(os.Stdin)
		for sc.Scan() {
			lines <- sc.Text()
		}
	}()
loop:
	for {
		var line string
		select {
		case <-ctx.Done():
			fmt.Println("\nnhận Ctrl+C: dừng nhắc hạn")
			break loop
		case l, ok := <-lines:
			if !ok {
				break loop // hết input
			}
			line = l
		}
		fields := strings.Fields(line)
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
			at, rest, err := takeDate(args)
			if err != nil {
				fmt.Println("ngày không hợp lệ:", err) // không thay đổi dữ liệu
				break
			}
			bookID, memberID, err := parseIDs(rest)
			if err != nil {
				fmt.Println(err)
				break
			}
			a.loan(cmd, bookID, memberID, at)
		case "overdue":
			a.overdue(time.Now())
		case "quit":
			break loop
		default:
			fmt.Printf("lệnh không hợp lệ: %q\n", cmd)
		}
	}
	stop()
	if err := a.save(); err != nil {
		fmt.Fprintln(os.Stderr, "lưu dữ liệu:", err)
		os.Exit(1)
	}
	fmt.Println("đã lưu", a.path, "- tạm biệt")
}

// takeDate tách cờ --date YYYY-MM-DD khỏi args; không có cờ thì dùng time.Now().
func takeDate(args []string) (time.Time, []string, error) {
	var rest []string
	at := time.Now()
	for i := 0; i < len(args); i++ {
		if args[i] != "--date" {
			rest = append(rest, args[i])
			continue
		}
		if i+1 >= len(args) {
			return at, nil, errors.New("thiếu giá trị sau --date")
		}
		t, err := time.ParseInLocation(time.DateOnly, args[i+1], catalog.VN)
		if err != nil {
			return at, nil, err
		}
		at = t
		i++
	}
	return at, rest, nil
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
	case "remote-list": // Bài 12: golib remote-list --api http://localhost:8080
		fs := flag.NewFlagSet("remote-list", flag.ExitOnError)
		api := fs.String("api", "http://localhost:8080", "địa chỉ golib-api")
		fs.Parse(args)
		books, err := apiclient.ListBooks(*api)
		if err != nil {
			fmt.Fprintln(os.Stderr, "remote-list:", err)
			os.Exit(1)
		}
		for _, b := range books {
			fmt.Printf("#%d %s (còn %d)\n", b.ID, b.Title, b.Available)
		}
		fmt.Printf("tổng %d sách\n", len(books))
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
