# GoLib

Hệ thống quản lý thư viện sách (CLI + HTTP JSON API) — mini-project học phần Golang cơ bản.

## Cấu trúc

```
cmd/golib/        CLI (Bài 1–11)
cmd/golib-api/    HTTP API (Bài 12–15)
cmd/genbooks/     sinh books_100k.json (Bài 14)
internal/catalog/ Book, Genre, nghiệp vụ mượn/trả
internal/store/   Store, MemoryStore, PGStore
internal/httpapi/ handler, router, middleware
internal/apiclient/ client gọi HTTP API
data/books.csv    dữ liệu mẫu
migrations/       schema PostgreSQL có phiên bản, nhúng vào binary (Bài 15)
```

## Lệnh kiểm chứng

```sh
gofmt -l .            # không in file nào
go vet ./...          # sạch
go test ./...         # pass
go test -race ./...   # Nhóm B: sạch
```

Kết quả Bài 1 (commit `ba0159e`):

![go run ./cmd/golib ở Bài 1](docs/anh/bai1-01-go-run.png)

![go test ./... ở Bài 1](docs/anh/bai1-02-go-test.png)

Kết quả Bài 2 (commit `770ee76`), `go test` gồm cả `cmd/golib` và `internal/catalog`:

![go run ./cmd/golib ở Bài 2](docs/anh/bai2-01-go-run.png)

![go test ./... ở Bài 2](docs/anh/bai2-02-go-test.png)

Kết quả Bài 3 (commit `d28cf69`, riêng ảnh build ở `d88d2e0`):

![go run ./cmd/golib và ./cmd/typesdemo ở Bài 3](docs/anh/bai3-01-go-run.png)

![go test -run "LateFee|TotalFine|Borrow|Apply" -v ./internal/catalog ở Bài 3](docs/anh/bai3-02-test-phi-con-tro.png)

![closuredemo, ptrdemo và escape analysis ở Bài 3](docs/anh/bai3-03-closure-escape.png)

![go test ./cmd/golib ./internal/... ở Bài 3](docs/anh/bai3-04-go-test.png)

![go build với -ldflags và build chéo ở Bài 3](docs/anh/bai3-05-toolchain-build.png)

Kết quả Bài 4 (commit `1eed0c5`):

![menu mượn/trả ở Bài 4](docs/anh/bai4-01-menu.png)

![bảng phí và TestLateFee ở Bài 4](docs/anh/bai4-02-bang-phi.png)

![list, shelf và TestOnShelf ở Bài 4](docs/anh/bai4-03-iterator-onshelf.png)

![go test ./cmd/golib ./internal/... ở Bài 4](docs/anh/bai4-04-go-test.png)

Kết quả Bài 5 (commit `10019d4`):

![test Filter/Map/MaxOf, lệnh titles và newest ở Bài 5](docs/anh/bai5-01-filter-map-maxof.png)

![go test -v ./internal/store ở Bài 5](docs/anh/bai5-02-repo.png)

![test generic method List.Map và Sum ở Bài 5](docs/anh/bai5-03-generic-method-sum.png)

![go test ./cmd/golib ./internal/... ở Bài 5](docs/anh/bai5-04-go-test.png)

Kết quả Bài 6 (commit `cc06ac6`):

![go test -run Catalog -v ./internal/catalog ở Bài 6](docs/anh/bai6-01-catalog.png)

![echo report | go run ./cmd/golib ở Bài 6](docs/anh/bai6-02-report.png)

![go test -run "Sorted|ByAuthor|OnShelf|Append" -v ./internal/catalog ở Bài 6](docs/anh/bai6-03-sap-xep-aliasing.png)

![go test -bench . -benchmem ./internal/catalog ở Bài 6](docs/anh/bai6-04-benchmark.png)

![go test ./cmd/golib ./internal/... ở Bài 6](docs/anh/bai6-05-go-test.png)

Kết quả Bài 7 (commit `4e853fa`):

![echo demo | go run ./cmd/golib ở Bài 7](docs/anh/bai7-01-demo.png)

![go test ./internal/store -v ở Bài 7](docs/anh/bai7-02-store.png)

![echo describe | go run ./cmd/golib ở Bài 7](docs/anh/bai7-03-describe.png)

![TestReport và lệnh tech ở Bài 7](docs/anh/bai7-04-report-tech.png)

![go test ./cmd/golib ./internal/... ở Bài 7](docs/anh/bai7-05-go-test.png)

Kết quả Bài 8 (commit `e4fce07`):

![TestBorrowErrors và lệnh lend ở Bài 8](docs/anh/bai8-01-borrow-errors.png)

![lệnh validate và import ở Bài 8](docs/anh/bai8-02-validate-import.png)

![TestLoanError và lệnh lend ở Bài 8](docs/anh/bai8-03-loan-error.png)

![lệnh trap và go vet ở Bài 8](docs/anh/bai8-04-nil-co-kieu.png)

![go test ./cmd/golib ./internal/... ở Bài 8](docs/anh/bai8-05-go-test.png)

Kết quả Bài 9 (commit `7756e7e`):

![lệnh import và importtime ở Bài 9](docs/anh/bai9-01-import-dong-thoi.png)

![printf 'fetch\nquit\n' | go run ./cmd/golib ở Bài 9](docs/anh/bai9-02-fetch.png)

![TestImportAll chạy 10 lần ở Bài 9](docs/anh/bai9-03-import-all.png)

![CGO_ENABLED=1 go test -race -count=10 ./internal/importer ở Bài 9](docs/anh/bai9-04-race.png)

![lệnh pipeline và sources ở Bài 9](docs/anh/bai9-05-pipeline-sources.png)

![go test -run "FetchTimeout|NoLeak" -v ./internal/importer ở Bài 9](docs/anh/bai9-06-synctest.png)

![go test ./cmd/golib ./internal/... ở Bài 9](docs/anh/bai9-07-go-test.png)

Kết quả Bài 10 (commit `8345359`):

![go test ./internal/store -run TestCSV -v ở Bài 10](docs/anh/bai10-01-test-csv.png)

![nạp, lưu và report ở Bài 10](docs/anh/bai10-02-nap-luu-report.png)

![import thư mục và sao lưu ở Bài 10](docs/anh/bai10-03-import-thu-muc.png)

![os.Root và lệnh init ở Bài 10](docs/anh/bai10-04-os-root-init.png)

![go test ./cmd/golib ./internal/... ở Bài 10](docs/anh/bai10-05-go-test.png)

Kết quả Bài 11 (commit `5419d25`):

![go test ./internal/catalog -run TestLateFee -v ở Bài 11](docs/anh/bai11-01-test-late-fee.png)

![borrow, return với --date và overdue ở Bài 11](docs/anh/bai11-02-date-overdue.png)

![nhắc hạn bằng --remind-every ở Bài 11](docs/anh/bai11-03-nhac-han.png)

![test TestLoop, TestDueSoon với -race ở Bài 11](docs/anh/bai11-04-test-remind-race.png)

![go test ./cmd/golib ./internal/... ở Bài 11](docs/anh/bai11-05-go-test.png)

Kết quả Bài 12 (commit `04ca5d7`):

![curl -i /health, POST /health và /books ở Bài 12](docs/anh/bai12-01-curl.png)

![Ctrl+C khi /debug/slow đang chạy ở Bài 12](docs/anh/bai12-02-tat-em.png)

![go run ./cmd/golib remote-list khi server chạy và tắt ở Bài 12](docs/anh/bai12-03-remote-list.png)

![go test ./internal/httpapi ./internal/apiclient -race -v ở Bài 12](docs/anh/bai12-04-test-httptest-race.png)

![go test ./cmd/golib ./internal/... và -race ở Bài 12](docs/anh/bai12-05-go-test.png)

Kết quả Bài 12, Tầng B (commit `cbb1b73`):

![go test ./internal/httpapi -run "TestHealthCtx|TestCSRF" -v ở Bài 12](docs/anh/bai12-06-health-csrf.png)

![curl /admin/reload và /books với Sec-Fetch-Site ở Bài 12](docs/anh/bai12-07-curl-csrf.png)

![go test ./cmd/golib ./internal/... và -race sau Tầng B ở Bài 12](docs/anh/bai12-08-go-test.png)

Kết quả Bài 13 (commit `bd3e2ec`):

![curl /books/{id}, DELETE, /authors và POST /books ở Bài 13](docs/anh/bai13-01-route.png)

![log của server và curl /debug/panic, /health ở Bài 13](docs/anh/bai13-02-middleware.png)

![curl POST /loans không key, có key, hết bản, quá giới hạn ở Bài 13](docs/anh/bai13-03-api-key.png)

![go test ./internal/httpapi -race -v ở Bài 13](docs/anh/bai13-04-test-httpapi-race.png)

![go vet, go test ./cmd/golib ./internal/... và -race ở Bài 13](docs/anh/bai13-05-go-test.png)

Kết quả Bài 13, Tầng B (commit `2837ee7`):

![go test -race -cover ./internal/httpapi/ ở Bài 13](docs/anh/bai13-06-race-cover.png)

![go test -run TestLoggingRecoverer FAIL khi đổi thứ tự middleware ở Bài 13](docs/anh/bai13-07-doi-thu-tu-middleware.png)

![curl /admin/stats và /admin/books/1 ở cổng 8080 và 9090 ở Bài 13](docs/anh/bai13-08-admin.png)

![go test ./internal/httpapi/ -run TestRoutes -v với std và chi ở Bài 13](docs/anh/bai13-09-test-routes-std-chi.png)

![go test ./cmd/golib ./internal/... và -race sau Tầng B ở Bài 13](docs/anh/bai13-10-go-test.png)

Kết quả Bài 14 (commit `54560f2`):

![go test ./internal/httpapi/ -run TestBookJSON -v và go vet ở Bài 14](docs/anh/bai14-01-test-book-json.png)

![curl POST /books đủ 6 trường hợp ở Bài 14](docs/anh/bai14-02-post-books.png)

![curl POST /loans và POST /events ở Bài 14](docs/anh/bai14-03-loans-events.png)

![go test TestCreateBookJSON, TestDateUnmarshal, TestLoanDueAt, TestEvents ở Bài 14](docs/anh/bai14-04-test-date-events.png)

![go test ./cmd/golib ./internal/... và -race ở Bài 14](docs/anh/bai14-05-go-test.png)

Kết quả Bài 14, Tầng B (commit `1fd3098`):

![go vet và go test -run TestV1vsV2 -v ở Bài 14](docs/anh/bai14-06-v1-vs-v2.png)

![go test -run TestCreateBookJSON -v với decodeJSON và decodeJSONv2 ở Bài 14](docs/anh/bai14-07-decode-v1-v2.png)

![genbooks và curl POST /books/import ở Bài 14](docs/anh/bai14-08-import-curl.png)

![go test -run TestImport -v và benchmark ở Bài 14](docs/anh/bai14-09-test-import.png)

![go test ./cmd/golib ./cmd/genbooks ./internal/... và -race sau Tầng B ở Bài 14](docs/anh/bai14-10-go-test.png)

Kết quả Bài 15 (commit `bcbd94b`), chạy với PostgreSQL 16.11 bản portable vì máy chưa có Docker, nên ảnh dùng `psql` và `pg_ctl stop` thay cho `docker exec` và `docker stop`:

![psql \dt, curl /health khi database chạy và tắt, khởi động server khi database tắt ở Bài 15](docs/anh/bai15-01-schema-health.png)

![curl POST /books, GET /books sau khi chạy lại server và SELECT ở Bài 15](docs/anh/bai15-02-pgstore.png)

![curl POST /loans và SELECT books, loans ở Bài 15](docs/anh/bai15-03-borrow.png)

![go test ./internal/store -v với PostgreSQL ở Bài 15](docs/anh/bai15-04-test-store.png)

![go vet, go test và go test -race ở Bài 15](docs/anh/bai15-05-go-test.png)

Kết quả Bài 15, Tầng B (commit `5213df1`), database test là PostgreSQL 16.11 bản portable ở cổng 5433:

![go test -race -count=1 -p 1 ./internal/store/ ở Bài 15](docs/anh/bai15-06-test-store.png)

![go test -v ./internal/store/ SKIP khi chưa đặt GOLIB_TEST_DATABASE_URL ở Bài 15](docs/anh/bai15-07-test-skip.png)

![go test -run TestConcurrent khi bỏ FOR UPDATE và sau khi khôi phục ở Bài 15](docs/anh/bai15-08-bo-for-update.png)

![SELECT schema_migrations sau hai lần Migrate và \di ở Bài 15](docs/anh/bai15-09-migrate.png)

![curl POST /books/import với ISBN trùng và sách year NULL ở Bài 15](docs/anh/bai15-10-import.png)

![go vet, go test và go test -race sau Tầng B ở Bài 15](docs/anh/bai15-11-go-test.png)

CLI menu (Bài 4): mỗi dòng một lệnh `list`, `borrow <isbn>`, `return <isbn>`, `fees`, `quit`:

```sh
printf 'borrow 9786041000002\nborrow 9786041000001\nreturn 9786041000001\nborrow 123\nhelp\nquit\nlist\n' | go run ./cmd/golib
# 7 dòng: GoLib v0.1 … tạm biệt (list sau quit không chạy); echo $? in 0
printf 'fees\nquit\n' | go run ./cmd/golib   # bảng phí 0–25 ngày, dòng cuối "25 ngày: 100000 đ"
go test -v ./internal/catalog                 # TestLateFeeSwitch: 6 subtest PASS
go test -run OnShelf -v ./internal/catalog   # Tầng B: iterator OnShelf/Indexed, break dừng sau 1 lần
printf 'list\nshelf\nquit\n' | go run ./cmd/golib   # shelf chỉ in sách còn trên kệ
```

Method & interface (Bài 7): `demo` và `describe` là hai lệnh minh hoạ của menu:

```sh
printf 'demo\nquit\n' | go run ./cmd/golib      # true, true, false, #1 Lập trình Go (2024) [Tech] 0/2, Genre(9)
printf 'describe\nquit\n' | go run ./cmd/golib  # 6 dòng Describe + "Available sau Borrow: 1"
go test -v ./internal/store                      # MemoryStore: Add/Get/Update/List, CountAvailable
go test ./internal/store -run TestReport -v      # Tầng B: Report dùng fakeReader, không cần MemoryStore
printf 'tech\nquit\n' | go run ./cmd/golib      # Tầng B: generic method Shelf.Map -> [Go Rust] [2015 2018]
```

Xử lý lỗi (Bài 8): `lend`, `validate`, `import` là ba lệnh minh hoạ của menu:

```sh
printf 'lend 99 1\nquit\n' | go run ./cmd/golib   # Không tìm thấy sách (ErrNotFound qua errors.Is)
go test ./internal/catalog -run TestBorrowErrors -v   # 4 test con: không có sách, hết bản, quá giới hạn, hợp lệ
printf 'validate\nquit\n' | go run ./cmd/golib   # 3 dòng lỗi từ errors.Join, trường lỗi đầu tiên là ISBN
printf 'import\nquit\n' | go run ./cmd/golib     # nhập 2/3 dòng, 1 lỗi (recover biến panic thành error)
printf 'lend 2 1\nquit\n' | go run ./cmd/golib   # Tầng B: LoanError, in book=2 (errors.AsType) và "Sách đã hết bản" (errors.Is)
printf 'trap\nquit\n' | go run ./cmd/golib      # Tầng B: nil có kiểu (validateBad) và errors.As với CodeError
go vet ./cmd/golib   # bỏ biến trung gian ở trap.go sẽ báo: %w wants operand of error type CodeError, not pointer type *CodeError
```

Concurrency (Bài 9):

```sh
printf 'import kho-a.csv kho-b.csv kho-c.csv\nquit\n' | go run ./cmd/golib   # 3 dòng "đang nhập" (thứ tự bất kỳ) rồi "xong"
printf 'importtime kho-a.csv kho-b.csv kho-c.csv\nquit\n' | go run ./cmd/golib   # tuần tự ~300ms, đồng thời ~100ms
printf 'fetch\nquit\n' | go run ./cmd/golib   # context timeout 100ms: kho-a kịp, kho-b "context deadline exceeded"
go test -count=10 -run TestImportAll -v ./internal/importer   # added=900 bad=2 mỗi lần
go test -race -count=10 ./internal/importer                   # -race cần cgo: Windows cài gcc (winget install BrechtSanders.WinLibs.POSIX.UCRT), đặt CGO_ENABLED=1
printf 'pipeline\nquit\n' | go run ./cmd/golib   # Tầng B: fan-out 3 stage parse -> C, Go, Rust
printf 'sources\nquit\n' | go run ./cmd/golib    # Tầng B: Group tự viết, kho-b lỗi nên huỷ kho-c (1 giờ)
go test -run "FetchTimeout|NoLeak" -v ./internal/importer   # Tầng B: testing/synctest, đồng hồ giả
```

I/O và file (Bài 10): CLI nạp `data/books.csv` khi khởi động và ghi đè file này khi `quit` (hết input mà không `quit` thì không lưu).

```sh
go test ./internal/store -run TestCSV -v   # đọc/ghi CSV, ca lỗi, round-trip
printf 'add 9786041000006,Nhà giả kim,Paulo Coelho,1988,Fiction,2\nquit\n' | go run ./cmd/golib   # thêm sách rồi lưu
printf 'report\nquit\n' | go run ./cmd/golib   # ghi data/report.txt, mỗi sách một dòng
printf 'import data/import\nquit\n' | go run ./cmd/golib   # nhập mọi .csv trong thư mục, sao lưu vào data/backup
go run ./cmd/golib init                  # Tầng B: tạo data/books.csv từ dữ liệu mẫu nhúng, đã có thì bỏ qua
go run ./cmd/golib import ../go.mod      # Tầng B: path escapes from parent
go test -run "Atomic|Outside|Init" -v ./internal/store ./cmd/golib
```

`import <tên>` chỉ đọc được bên trong `data/` (`os.Root`). Ca thư mục chỉ đọc và symlink trong test bị bỏ qua trên Windows.

Thời gian (Bài 11): `borrow` và `return` nhận ISBN hoặc ID, kèm `--date YYYY-MM-DD` nếu cần (không có thì lấy giờ hiện tại). Ngày tính theo múi giờ `Asia/Ho_Chi_Minh`. Phiếu mượn chỉ lưu trong bộ nhớ, thoát CLI là mất.

```sh
go test ./internal/catalog -run TestLateFee -v   # hạn trả và phí trễ theo ngày lịch Việt Nam
printf 'borrow 1 --date 2026-10-08\nreturn 1 --date 2026-10-25\n' | go run ./cmd/golib   # hạn trả 22/10/2026, trễ 3 ngày, phí 15000 đ
printf 'borrow 1 --date 2026-01-01\noverdue\n' | go run ./cmd/golib                      # phiếu chưa trả đã quá hạn
```

Tầng B, nhắc hạn trả: `--remind-every` bật vòng nhắc, mỗi chu kỳ ghi log các phiếu mượn trong phiên còn hạn không quá 48 giờ; Ctrl+C để thoát.

```sh
go test -race -run "TestLoop|TestDueSoon" -v ./internal/remind
go run ./cmd/golib --remind-every 2s   # rồi gõ: borrow 1 --date <ngày cách đây 13 ngày>
```

HTTP API (từ Bài 12). Từ Bài 15 server cần PostgreSQL và biến `DATABASE_URL`, xem mục PostgreSQL ở cuối:

```sh
go run ./cmd/golib-api                # lắng nghe cổng 8080, Ctrl+C để tắt êm
curl -i localhost:8080/health         # 200, {"db":"up","status":"ok"}
curl -i -X POST localhost:8080/health # 405, Allow: GET, HEAD
curl -i localhost:8080/books          # mảng JSON các sách
curl localhost:8080/debug/slow        # nhấn Ctrl+C ở server trong 3 giây chờ: vẫn nhận "done", server in "đã tắt êm"
go run ./cmd/golib remote-list --api http://localhost:8080   # danh sách lấy từ server; server tắt thì báo connection refused
go test ./internal/... -race -v       # TestHealth, TestBooksOverNetwork, TestRun, TestListBooks
```

Tầng B, chống CSRF: `http.CrossOriginProtection` bọc toàn bộ API, tin cậy origin `https://admin.golib.example`. `/admin/reload` không yêu cầu API key.

```sh
go test ./internal/httpapi -run "TestHealthCtx|TestCSRF" -v
curl -i -X POST localhost:8080/admin/reload                                  # 200, thêm các sách trong data/books.csv chưa có trong kho, trả số sách đã thêm
curl -i -X POST -H "Sec-Fetch-Site: cross-site" localhost:8080/admin/reload  # 403 Forbidden
curl -i -H "Sec-Fetch-Site: cross-site" localhost:8080/books                 # 200, GET không bị chặn
```

Routing & middleware (Bài 13): `POST /books` và `POST /loans` cần header `X-API-Key`; key mẫu `k-alice` là bạn đọc 1, `k-bob` là bạn đọc 2. Hai bạn đọc này phải có trong bảng `members`. ID sách trong các lệnh dưới đây tính cho kho đã có 3 sách. Mỗi request ghi một dòng log ra stderr.

```sh
curl -i localhost:8080/books/1             # 200; /books/abc trả 400, /books/99 trả 404
curl -i -X DELETE localhost:8080/books/1   # 405, Allow: GET, HEAD
J='Content-Type: application/json'         # từ Bài 14, POST thiếu header này trả 415
curl -i -X POST localhost:8080/books -H "$J" -H "X-API-Key: k-alice" -d '{"isbn":"9780000000001","title":"Go","copies":1}'   # 201, Location: /books/4; ISBN trùng trả 409
curl -i -X POST localhost:8080/loans -d '{"book_id":1}'                           # 401
curl -i -X POST localhost:8080/loans -H "$J" -H "X-API-Key: k-alice" -d '{"book_id":1}'   # 201, "member_id":1; quá 3 cuốn hoặc hết bản trả 409
curl -i localhost:8080/debug/panic         # 500 {"error":"internal error"}, server vẫn chạy
go test ./internal/httpapi -race -v
```

Tầng B, nhánh quản trị và router chi: `/admin/` cần API key, có ở cổng 8080 và ở server riêng `127.0.0.1:9090` (chỉ gọi được từ chính máy chạy server). `ChiRoutes()` là bản dùng chi v5 của `Routes()`, chỉ để so sánh trong test; server chạy bằng `ServeMux`.

```sh
curl -i -H "X-API-Key: k-alice" localhost:8080/admin/stats            # 200; không key trả 401, -X POST trả 405
curl -i -H "X-API-Key: k-alice" 127.0.0.1:9090/admin/stats            # 200, cùng dữ liệu
curl -i -X DELETE -H "X-API-Key: k-alice" localhost:8080/admin/books/1   # 204, xoá sách 1; sách đã có phiếu mượn trả 409
go test -race -cover ./internal/httpapi/
go test ./internal/httpapi/ -run TestRoutes -v                        # cùng một bảng cho std/... và chi/...
```

Chi khác `ServeMux` ở hai điểm: `HEAD` trên route `GET` trả 405, và header `Allow` của 405 là `GET` thay vì `GET, HEAD`.

JSON (Bài 14): body của `POST` phải có `Content-Type: application/json`, tối đa 1 MiB, không có khoá lạ. Mã lỗi: 400 JSON sai, 413 quá lớn, 415 sai Content-Type, 422 đúng cú pháp nhưng giá trị không hợp lệ.

```sh
go test ./internal/httpapi/ -run TestBookJSON -v
B='localhost:8080/books'; K='X-API-Key: k-alice'; J='Content-Type: application/json'
curl -i -X POST $B -H "$K" -H "$J" -d '{"isbn":"9780134190440","title":"Go","copies":1}'          # 201, có Location
curl -i -X POST $B -H "$K" -d '{"isbn":"9780134190440","title":"Go","copies":1}'                  # 415
curl -i -X POST $B -H "$K" -H "$J" -d '{"isbn":"1",}'                                             # 400, JSON sai cú pháp ở byte 13
curl -i -X POST $B -H "$K" -H "$J" -d '{"isbn":"9780134190440","title":"Go","copies":1,"id":5}'   # 400, unknown field "id"
curl -i -X POST $B -H "$K" -H "$J" -d '{"isbn":"123","title":" ","copies":0}'                     # 422, fields có isbn, title, copies
printf '{"title":"%s"}' "$(head -c 2097152 /dev/zero | tr '\0' a)" | curl -i -X POST $B -H "$K" -H "$J" -d @-   # 413
curl -i -X POST localhost:8080/events -H "$J" -d '{"type":"loan.returned","data":{"loan_id":42}}'   # 200, {"result":"trả phiếu 42"}
```

`POST /events` nhận `book.created` và `loan.returned`, chỉ đọc và mô tả sự kiện, chưa đổi dữ liệu nên không cần API key.

Tầng B, `encoding/json/v2` và nhập sách bằng streaming: `POST /books` vẫn dùng `decodeJSON` (v1); `decodeJSONv2` chạy trong test với cùng bảng mã lỗi. `POST /books/import` nhận mảng JSON tối đa 50 MiB; một phần tử lỗi thì không nhập sách nào.

```sh
go test ./internal/httpapi/ -run TestV1vsV2 -v          # 5 khác biệt giữa v1 và v2, và DefaultOptionsV1
go test ./internal/httpapi/ -run TestCreateBookJSON -v  # bảng mã 201/400/413/415/422 với v1/... và v2/...
go run ./cmd/genbooks                                   # ghi books_100k.json (không commit)
curl -X POST localhost:8080/books/import -H "X-API-Key: k-alice" -H "Content-Type: application/json" --data-binary @books_100k.json   # {"imported":100000}
go test ./internal/httpapi/ -run TestImport -v
go test ./internal/httpapi/ -run '^$' -bench Import     # streaming so với đọc cả body
```

Muốn xem mã thoát của server thì chạy binary (`go build -o bin/golib-api ./cmd/golib-api`), vì `go run` trả mã thoát của chính nó.

Go workspace (Bài 2, Tầng B): `cmd/checkisbn` dùng module `github.com/vinhnx-2182/isbn` đặt cạnh thư mục `golib`, nối bằng `go.work` ở thư mục cha (không dùng `replace`):

```sh
cd ..
go work init ./golib ./isbn ./golibtools
cd golib && go run ./cmd/checkisbn   # true false
GOWORK=off go build ./...            # no required module provides package .../isbn
```

PostgreSQL 16 (từ Bài 15):

```sh
docker run -d --name golib-db -e POSTGRES_USER=golib \
  -e POSTGRES_PASSWORD=secret -e POSTGRES_DB=golib \
  -p 5432:5432 postgres:16

export DATABASE_URL='postgres://golib:secret@localhost:5432/golib?sslmode=disable'
go run ./cmd/golib-api                        # tự chạy migrations/ còn thiếu; DB tắt thì dừng ngay, báo "ping db: ..."

# ở terminal khác, sau khi server đã tạo bảng
docker exec -it golib-db psql -U golib -c "\dt"
docker exec -it golib-db psql -U golib -c "INSERT INTO members (name, email) VALUES ('Alice', 'alice@example.com'), ('Bob', 'bob@example.com')"
curl -i -X POST localhost:8080/admin/reload   # nạp 5 sách mẫu
curl -i localhost:8080/health                 # 200; docker stop golib-db rồi gọi lại: 503, {"db":"down","status":"degraded"}
```

Test tầng store chạy cùng một bộ test cho `MemoryStore` và `PGStore`. Phần `PGStore` cần `GOLIB_TEST_DATABASE_URL`, không đặt thì bị bỏ qua. Mỗi test xoá sạch (`TRUNCATE`) các bảng trước khi chạy, nên phải dùng database riêng, không trỏ vào `DATABASE_URL`.

```sh
docker run -d --name golib-test-db -e POSTGRES_USER=golib \
  -e POSTGRES_PASSWORD=secret -e POSTGRES_DB=golib_test \
  -p 5433:5432 postgres:16
export GOLIB_TEST_DATABASE_URL='postgres://golib:secret@localhost:5433/golib_test?sslmode=disable'
go test -race -count=1 -p 1 ./internal/store/
```

Tầng B, migration có phiên bản và nhập sách bằng prepared statement: `store.Migrate` chạy các file `migrations/NNN_*.sql` chưa có trong bảng `schema_migrations`. Database đã tạo bảng bằng cách chạy tay `001_init.sql` thì phải tạo lại, vì `Migrate` không biết file đó đã chạy. Năm xuất bản không rõ lưu là `NULL`, JSON không có khoá `year`.

```sh
docker exec -it golib-db psql -U golib -c "SELECT version FROM schema_migrations ORDER BY version"   # 1, 2
docker exec -it golib-db psql -U golib -c "\di"                                                      # có loans_book_idx
B='{"title":"A","copies":1,"isbn"'
curl -i -X POST localhost:8080/books/import -H "X-API-Key: k-alice" -H "Content-Type: application/json" \
  -d "[$B:\"9790000000001\"},$B:\"9790000000002\"},$B:\"9790000000001\"}]"   # 400, "sách thứ 2: ... (SQLSTATE 23505)", không nhập sách nào
```
