# GoLib — Bài nộp Golang cơ bản - Exercise 1

Repository: https://github.com/thaipt-0042/golib

---

## Exercise 1 — M1 Dựng dự án (Bài 1–2)

### Link commit

- Bài 1: https://github.com/thaipt-0042/golib/commit/1f7bcb24b907fb1a4c7079e09bb35fdce4b6172b
- Bài 2: https://github.com/thaipt-0042/golib/commit/27df3a98cf173ac4248718a0d1aeebf7e8cfdc86

### Ảnh chụp kết quả go run, go test, gofmt -l ./, go vet ./...

![go run, go test](images/ex1-go-run-test-gofmt-vet.png)

### Cấu trúc module/package

```
├── go.work                 [B] go work init ./golib ./isbn + go work use ./golibtools
│
├── golib/                  ← gốc repo nộp bài, chạy gofmt / go vet / go test ở đây
│   ├── go.mod              # module github.com/thaipt-0042/golib
│   │                       # go 1.27.x
│   │                       # require golang.org/x/text v0.x.y (không có replace)
│   ├── go.sum
│   ├── cmd/
│   │   ├── golib/
│   │   │   ├── main.go         # version (khởi tạo bằng hàm), init(), banner(version),
│   │   │   │                   # crand "crypto/rand", "math/rand/v2"
│   │   │   ├── banner.go       # func banner(v string) string
│   │   │   └── banner_test.go  # TestBanner
│   │   └── checkisbn/      [B]
│   │       └── main.go     [B] in isbn.Valid("9786041234567"), isbn.Valid("123")
│   ├── internal/
│   │   └── catalog/
│   │       ├── catalog.go      # MaxLoans, titles, init, Add, normalize, Count(), NormalizeAuthor()
│   │       └── catalog_test.go # test NormalizeAuthor("nguyễn nhật ánh")
│   └── bin/                # file build ra, nên cho vào .gitignore
│       ├── golib           # go build -o bin/golib ./cmd/golib
│       └── golib.exe       [B] build chéo Windows amd64
│
├── isbn/                   [B]
│   ├── go.mod              [B] module github.com/thaipt-0042/isbn
│   └── isbn.go             [B] func Valid(s string) bool: đúng 13 chữ số
│
└── golibtools/             [B]
    ├── go.mod              [B] module thứ ba
    └── main.go             [B] import golib/internal/catalog, build sẽ báo lỗi internal
```

### Bài tập Tầng B

![Tầng B](images/ex1-tang-b.png)

---
