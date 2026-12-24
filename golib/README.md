# GoLib — bản bàn giao (Bài 15)

GoLib là dịch vụ quản lý thư viện viết bằng Go 1.27: CLI (`cmd/golib`) và HTTP JSON API (`cmd/golib-api`) lưu trên PostgreSQL 16.

## Yêu cầu
- Go 1.27.x, Docker, curl
- Module: `github.com/thaipt-0042/golib`

## 1. Chạy PostgreSQL 16 bằng Docker
```bash
docker run -d --name golib-db -e POSTGRES_USER=golib -e POSTGRES_PASSWORD=secret \
  -e POSTGRES_DB=golib -p 5432:5432 postgres:16
export DATABASE_URL="postgres://golib:secret@localhost:5432/golib?sslmode=disable"
```

## 2. Tải thư viện và kiểm tra
```bash
go mod download && go mod verify
gofmt -l .        # không in gì
go vet ./...      # không in gì
go test ./...     # các test PostgreSQL tự SKIP nếu chưa đặt GOLIB_TEST_DATABASE_URL
```

## 3. Chạy API
```bash
go run ./cmd/golib-api            # tự chạy migration (schema_migrations)
go run ./cmd/golib-api -memory    # chạy không cần DB, dữ liệu mẫu trong bộ nhớ
```
- Server public: `:8080`. Server admin: `127.0.0.1:9090` (GET /stats, DELETE /books/{id}).
- API key (header `X-API-Key`): `k-alice` → bạn đọc 1, `k-bob` → bạn đọc 2. Có thể đổi bằng `GOLIB_API_KEYS="k-alice:1,k-bob:2"`.
- Migration tự áp khi khởi động. Nếu đã chạy `001_init.sql` bằng psql trước đó, hãy xoá bảng hoặc thêm dòng `INSERT INTO schema_migrations (version) VALUES (1)` để Migrate không áp lại.

Tạo bạn đọc (bảng members):
```bash
docker exec -it golib-db psql -U golib -c \
  "INSERT INTO members (name, email) VALUES ('Alice','alice@golib.example'), ('Bob','bob@golib.example')"
```

## 4. Nghiệm thu bằng curl
```bash
curl -i localhost:8080/health                                   # 200 {"db":"up","status":"ok"}
curl -i -X POST localhost:8080/books -H "X-API-Key: k-alice" -H "Content-Type: application/json" \
  -d '{"isbn":"9780134190440","title":"The Go Programming Language","author":"Donovan, Kernighan","year":2015,"genre":"tech","copies":2}'   # 201 + Location
curl -i -X POST localhost:8080/books -H "X-API-Key: k-alice" -H "Content-Type: application/json" \
  -d '{"isbn":"9780134190440","title":"Go","copies":1}'          # 409 trùng ISBN
curl -i localhost:8080/books                                    # 200 danh sách
curl -i localhost:8080/books/1                                  # 200
curl -i localhost:8080/books/99                                 # 404
curl -i -X DELETE localhost:8080/books/1                        # 405, Allow: GET, HEAD
curl -i -X POST localhost:8080/loans -H "Content-Type: application/json" -d '{"book_id":1}'                         # 401
curl -i -X POST localhost:8080/loans -H "X-API-Key: k-alice" -H "Content-Type: application/json" -d '{"book_id":1}'   # 201, due_at = +14 ngày
curl -i -X POST localhost:8080/books -H "X-API-Key: k-alice" -d '{}'                                                # 415
curl -i -H "X-API-Key: k-alice" localhost:8080/admin/stats       # 200
curl -i -X POST localhost:8080/books/import -H "X-API-Key: k-alice" -H "Content-Type: application/json" \
  --data-binary @books_100k.json                                # 200 {"imported":100000}  (sinh file: go run ./cmd/genbooks)
docker stop golib-db && curl -i localhost:8080/health            # 503 {"db":"down","status":"degraded"}
```

## 5. Test với PostgreSQL thật
```bash
docker run -d --name golib-test-db -e POSTGRES_USER=golib -e POSTGRES_PASSWORD=secret \
  -e POSTGRES_DB=golib -p 5433:5432 postgres:16
export GOLIB_TEST_DATABASE_URL="postgres://golib:secret@localhost:5433/golib?sslmode=disable"
go test -race -count=1 -p 1 ./...
```
`-p 1` buộc các package chạy lần lượt, vì test dùng chung một DB và TRUNCATE dữ liệu.

## Cấu trúc
```
cmd/golib          CLI: catalog CSV, mượn/trả có ngày, nhắc hạn
cmd/golib-api      HTTP JSON API
cmd/genbooks       sinh dữ liệu nhập thử
internal/catalog   kiểu và quy tắc nghiệp vụ (Book, Genre, Loan, LateFee, DueDate, lỗi)
internal/store     MemoryStore, FileStore (CSV), PGStore, Migrate + migrations/
internal/httpapi   router, middleware, JSON
internal/apiclient client gọi API
internal/importer  nhập đồng thời (worker pool, pipeline)
internal/remind    vòng nhắc hạn
```
