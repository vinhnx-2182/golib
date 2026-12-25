package store

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/vinhnx-2182/golib/internal/catalog"
)

// openTestPG tạo PGStore trên một schema riêng, xoá khi test xong, nên không đụng dữ liệu có sẵn trong database.
// Có 2 bạn đọc, ID 1 và 2. Bỏ qua test khi không đặt TEST_DATABASE_URL.
func openTestPG(t *testing.T) *PGStore {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL (dạng postgres://...)")
	}
	admin, err := OpenDB(t.Context(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	schema := fmt.Sprintf("golib_test_%d", time.Now().UnixNano())
	if _, err := admin.Exec("CREATE SCHEMA " + schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := admin.Exec("DROP SCHEMA " + schema + " CASCADE"); err != nil {
			t.Error(err)
		}
		admin.Close()
	})

	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	db, err := OpenDB(t.Context(), u.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })

	script, err := os.ReadFile("../../migrations/001_init.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(string(script)); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO members (name, email) VALUES ('Alice', 'alice@example.com'), ('Bob', 'bob@example.com')`); err != nil {
		t.Fatal(err)
	}
	return NewPGStore(db)
}

// eachStore chạy cùng một test trên MemoryStore và PGStore: hai kho phải xử sự như nhau.
func eachStore(t *testing.T, test func(t *testing.T, st Store)) {
	t.Run("memory", func(t *testing.T) { test(t, NewMemoryStore()) })
	t.Run("pg", func(t *testing.T) { test(t, openTestPG(t)) })
}

func isbn(i int) string { return fmt.Sprintf("979%010d", i) }

// mustAdd thêm sách có số bản cho trước và trả ID.
func mustAdd(t *testing.T, st Store, i, copies, available int) int {
	t.Helper()
	b, err := st.AddBook(t.Context(), catalog.Book{ISBN: isbn(i), Title: "Sách", Copies: copies, Available: available})
	if err != nil {
		t.Fatal(err)
	}
	return b.ID
}

func TestStoreBooks(t *testing.T) {
	eachStore(t, func(t *testing.T, st Store) {
		ctx := t.Context()
		if books, err := st.ListBooks(ctx); err != nil || books == nil || len(books) != 0 {
			t.Errorf("ListBooks kho rỗng = %v, %v; muốn slice rỗng khác nil", books, err)
		}
		in := catalog.Book{ISBN: isbn(1), Title: "Số Đỏ", Author: "Vũ Trọng Phụng", Year: 1936, Genre: catalog.Tech, Copies: 3, Available: 2}
		added, err := st.AddBook(ctx, in)
		want := in
		want.ID = 1
		if err != nil || added != want {
			t.Fatalf("AddBook = %+v, %v; muốn %+v", added, err, want)
		}
		if got, err := st.GetBook(ctx, 1); err != nil || got != want {
			t.Errorf("GetBook = %+v, %v; muốn %+v", got, err, want)
		}
		if _, err := st.AddBook(ctx, in); !errors.Is(err, catalog.ErrDuplicate) {
			t.Errorf("AddBook trùng ISBN = %v, muốn ErrDuplicate", err)
		}
		if _, err := st.GetBook(ctx, 99); !errors.Is(err, catalog.ErrNotFound) {
			t.Errorf("GetBook(99) = %v, muốn ErrNotFound", err)
		}
		id2 := mustAdd(t, st, 2, 1, 1)
		if books, err := st.ListBooks(ctx); err != nil || len(books) != 2 || books[0] != want || books[1].ID != id2 {
			t.Errorf("ListBooks = %+v, %v", books, err)
		}
		if err := st.DeleteBook(ctx, id2); err != nil {
			t.Errorf("DeleteBook = %v", err)
		}
		if err := st.DeleteBook(ctx, id2); !errors.Is(err, catalog.ErrNotFound) {
			t.Errorf("DeleteBook lần hai = %v, muốn ErrNotFound", err)
		}
		if s, err := st.Stats(ctx); err != nil || s != (Stats{Books: 1, Available: 2}) {
			t.Errorf("Stats = %+v, %v", s, err)
		}
	})
}

func TestStoreAddBooks(t *testing.T) {
	eachStore(t, func(t *testing.T, st Store) {
		mustAdd(t, st, 0, 1, 1)
		batch := func(ids ...int) (books []catalog.Book) {
			for _, i := range ids {
				books = append(books, catalog.Book{ISBN: isbn(i), Title: fmt.Sprint("Sách ", i), Genre: catalog.History, Copies: 2, Available: 2})
			}
			return books
		}
		cases := []struct {
			name  string
			books []catalog.Book
			dup   int // chỉ số bị báo trùng, -1 là thành công
			total int // số sách trong kho sau đó
		}{
			{"trùng trong danh sách", batch(1, 2, 1), 2, 1},
			{"trùng với kho", batch(3, 0), 1, 1},
			{"rỗng", nil, -1, 1},
			{"hợp lệ", batch(9, 5, 7), -1, 4},
		}
		for _, c := range cases {
			err := st.AddBooks(t.Context(), c.books)
			if c.dup < 0 && err != nil {
				t.Errorf("%s: %v", c.name, err)
			}
			if e, ok := errors.AsType[*ItemError](err); c.dup >= 0 && (!ok || e.Index != c.dup || !errors.Is(err, catalog.ErrDuplicate)) {
				t.Errorf("%s: lỗi = %v, muốn ErrDuplicate ở phần tử %d", c.name, err, c.dup)
			}
			books, err := st.ListBooks(t.Context())
			if err != nil || len(books) != c.total {
				t.Errorf("%s: kho có %d sách, %v; muốn %d", c.name, len(books), err, c.total)
			}
			if c.total == 4 {
				var got []string
				for _, b := range books[1:] {
					got = append(got, b.Title)
				}
				if s := strings.Join(got, ","); s != "Sách 9,Sách 5,Sách 7" { // ID theo thứ tự danh sách
					t.Errorf("thứ tự = %s", s)
				}
			}
		}
	})
}

func TestStoreBorrow(t *testing.T) {
	eachStore(t, func(t *testing.T, st Store) {
		ctx := t.Context()
		at := time.Date(2026, 10, 8, 9, 0, 0, 0, catalog.VN)
		many, empty := mustAdd(t, st, 1, 5, 5), mustAdd(t, st, 2, 1, 0)

		loan, err := st.Borrow(ctx, many, 1, at)
		if err != nil || loan.ID != 1 || loan.BookID != many || loan.MemberID != 1 || !loan.DueAt.Equal(at.AddDate(0, 0, 14)) {
			t.Fatalf("Borrow = %+v, %v", loan, err)
		}
		// check kiểm tra số bản còn và số phiếu: lần mượn bị từ chối không được đổi gì.
		check := func(name string, available, loans int) {
			t.Helper()
			if s, err := st.Stats(ctx); err != nil || s.Available != available || s.Loans != loans {
				t.Errorf("%s: Stats = %+v, %v; muốn available %d, loans %d", name, s, err, available, loans)
			}
		}
		check("mượn hợp lệ", 4, 1)

		for _, c := range []struct {
			name string
			book int
			want error
		}{{"hết bản", empty, catalog.ErrNoCopies}, {"không có sách", 99, catalog.ErrNotFound}} {
			_, err := st.Borrow(ctx, c.book, 1, at)
			if _, ok := errors.AsType[*catalog.LoanError](err); !ok || !errors.Is(err, c.want) {
				t.Errorf("%s: %v, muốn *LoanError bọc %v", c.name, err, c.want)
			}
			check(c.name, 4, 1)
		}

		for range 2 {
			if _, err := st.Borrow(ctx, many, 1, at); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := st.Borrow(ctx, many, 1, at); !errors.Is(err, catalog.ErrLimitReached) {
			t.Errorf("cuốn thứ 4 = %v, muốn ErrLimitReached", err)
		}
		check("cuốn thứ 4", 2, 3)
		if err := st.DeleteBook(ctx, many); !errors.Is(err, catalog.ErrHasLoans) {
			t.Errorf("xoá sách có phiếu = %v, muốn ErrHasLoans", err)
		}
	})
}

// Nhiều lần mượn cùng lúc không vượt số bản và không vượt giới hạn của bạn đọc.
func TestStoreBorrowConcurrent(t *testing.T) {
	eachStore(t, func(t *testing.T, st Store) {
		ids := []int{mustAdd(t, st, 1, 2, 2), mustAdd(t, st, 2, 10, 10), mustAdd(t, st, 3, 10, 10)}
		var wg sync.WaitGroup
		for i := range 30 {
			wg.Go(func() {
				_, err := st.Borrow(context.Background(), ids[i%3], 1+i%2, time.Now())
				if err != nil && !errors.Is(err, catalog.ErrNoCopies) && !errors.Is(err, catalog.ErrLimitReached) {
					t.Errorf("Borrow = %v", err)
				}
			})
		}
		wg.Wait()
		if s, err := st.Stats(t.Context()); err != nil || s.Loans != 2*catalog.MaxLoans || s.Available != 22-s.Loans {
			t.Errorf("Stats = %+v, %v; muốn 6 phiếu và 16 bản còn", s, err)
		}
	})
}

func TestPGBorrowUnknownMember(t *testing.T) {
	st := openTestPG(t)
	id := mustAdd(t, st, 1, 1, 1)
	if _, err := st.Borrow(t.Context(), id, 99, time.Now()); !errors.Is(err, catalog.ErrNotFound) {
		t.Errorf("Borrow với bạn đọc lạ = %v, muốn ErrNotFound", err)
	}
}

func TestOpenDBUnreachable(t *testing.T) {
	_, err := OpenDB(t.Context(), "postgres://golib:s3cr3t@127.0.0.1:1/golib?sslmode=disable")
	if err == nil || !strings.HasPrefix(err.Error(), "ping db: ") {
		t.Fatalf("lỗi = %v, muốn bắt đầu bằng \"ping db: \"", err)
	}
	if strings.Contains(err.Error(), "s3cr3t") {
		t.Errorf("lỗi lộ mật khẩu: %v", err)
	}
}
