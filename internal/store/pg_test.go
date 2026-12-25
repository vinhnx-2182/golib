package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/vinhnx-2182/golib/internal/catalog"
)

// warmPool mở sẵn n kết nối. Không có bước này thì lần mượn đầu xong trước khi các kết nối khác kịp mở,
// nên các transaction chạy lần lượt và test vẫn đạt dù Borrow thiếu khoá.
func warmPool(t *testing.T, db *sql.DB, n int) {
	t.Helper()
	conns := make([]*sql.Conn, n)
	for i := range conns {
		c, err := db.Conn(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		conns[i] = c
	}
	for _, c := range conns {
		c.Close() // trả về pool
	}
}

// borrowAll gọi mọi Borrow(books[i], members[i]) cùng lúc, trả số lần thành công. Lỗi khác want làm test hỏng.
func borrowAll(t *testing.T, st Store, books, members []int, want error) int {
	t.Helper()
	errs := make([]error, len(books))
	var wg sync.WaitGroup
	for i := range books {
		wg.Go(func() { _, errs[i] = st.Borrow(t.Context(), books[i], members[i], time.Now()) })
	}
	wg.Wait()
	ok := 0
	for _, err := range errs {
		if err == nil {
			ok++
		} else if !errors.Is(err, want) {
			t.Errorf("Borrow = %v, muốn %v", err, want)
		}
	}
	return ok
}

// 10 bạn đọc cùng mượn một sách có 3 bản: đúng 3 người mượn được.
func TestConcurrentBorrow(t *testing.T) {
	db := testDB(t)
	addMembers(t, db, 10)
	warmPool(t, db, 10)
	st := NewPGStore(db)
	id := mustAdd(t, st, 1, 3, 3)
	books, members := make([]int, 10), make([]int, 10)
	for i := range books {
		books[i], members[i] = id, i+1
	}
	if ok := borrowAll(t, st, books, members, catalog.ErrNoCopies); ok != 3 {
		t.Errorf("%d người mượn được, muốn 3", ok)
	}
	if s, err := st.Stats(t.Context()); err != nil || s.Available != 0 || s.Loans != 3 {
		t.Errorf("Stats = %+v, %v; muốn 0 bản còn, 3 phiếu", s, err)
	}
}

// Một bạn đọc cùng lúc mượn 6 sách khác nhau: đúng 3 phiếu.
func TestConcurrentSameMember(t *testing.T) {
	db := testDB(t)
	addMembers(t, db, 1)
	warmPool(t, db, 6)
	st := NewPGStore(db)
	books, members := make([]int, 6), make([]int, 6)
	for i := range books {
		books[i], members[i] = mustAdd(t, st, i, 1, 1), 1
	}
	if ok := borrowAll(t, st, books, members, catalog.ErrLimitReached); ok != catalog.MaxLoans {
		t.Errorf("số phiếu thành công = %d, muốn %d", ok, catalog.MaxLoans)
	}
	if s, err := st.Stats(t.Context()); err != nil || s.Available != 3 || s.Loans != 3 {
		t.Errorf("Stats = %+v, %v; muốn 3 bản còn, 3 phiếu", s, err)
	}
}

func TestMigrateTwice(t *testing.T) {
	db := testDB(t) // đã Migrate một lần
	if err := Migrate(t.Context(), db); err != nil {
		t.Fatalf("Migrate lần hai = %v", err)
	}
	var versions string
	err := db.QueryRow(`SELECT string_agg(version::text, ',' ORDER BY version) FROM schema_migrations`).Scan(&versions)
	if err != nil || versions != "1,2" {
		t.Errorf("schema_migrations = %q, %v; muốn 1,2", versions, err)
	}
}

// Sách không rõ năm: cột year là NULL, đọc lại ra JSON không có khoá year. Đúng cho cả hai đường ghi.
func TestPGNullYear(t *testing.T) {
	db := testDB(t)
	st := NewPGStore(db)
	mustAdd(t, st, 1, 1, 1)
	err := st.ImportBooks(t.Context(), []catalog.Book{
		{ISBN: isbn(2), Title: "Không rõ năm", Copies: 1, Available: 1},
		{ISBN: isbn(3), Title: "Có năm", Year: 1936, Copies: 1, Available: 1},
	})
	if err != nil {
		t.Fatal(err)
	}
	for id, want := range map[int]sql.Null[int]{1: {}, 2: {}, 3: {V: 1936, Valid: true}} {
		var year sql.Null[int]
		if err := db.QueryRow(`SELECT year FROM books WHERE id = $1`, id).Scan(&year); err != nil || year != want {
			t.Errorf("sách %d: cột year = %+v, %v; muốn %+v", id, year, err, want)
		}
		b, err := st.GetBook(t.Context(), id)
		if err != nil {
			t.Fatal(err)
		}
		js, err := json.Marshal(b)
		if err != nil || strings.Contains(string(js), `"year"`) != want.Valid {
			t.Errorf("sách %d: JSON = %s, %v", id, js, err)
		}
	}
}

// Lỗi trùng ISBN giữ thông điệp gốc của PostgreSQL và không để lại sách nào.
func TestPGImportDuplicate(t *testing.T) {
	st := NewPGStore(testDB(t))
	var books []catalog.Book
	for _, i := range []int{1, 2, 1} {
		books = append(books, catalog.Book{ISBN: isbn(i), Title: "Sách", Copies: 1, Available: 1})
	}
	err := st.ImportBooks(t.Context(), books)
	if err == nil || !strings.Contains(err.Error(), "sách thứ 2") || !strings.Contains(err.Error(), "SQLSTATE 23505") {
		t.Errorf("lỗi = %v, muốn có \"sách thứ 2\" và \"SQLSTATE 23505\"", err)
	}
	if s, err := st.Stats(t.Context()); err != nil || s.Books != 0 {
		t.Errorf("Stats = %+v, %v; muốn 0 sách", s, err)
	}
}
