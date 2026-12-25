package httpapi

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/vinhnx-2182/golib/internal/catalog"
	"github.com/vinhnx-2182/golib/internal/store"
)

// newTestAPI tạo API trên st, bỏ log, với hai key của bài tập.
func newTestAPI(st store.Store) *API {
	return New(st, slog.New(slog.DiscardHandler), map[string]int{"k-alice": 1, "k-bob": 2})
}

// threeBooks là kho có 3 sách, ID 1–3; sách 2 đã hết bản.
func threeBooks() *store.MemoryStore {
	st := store.NewMemoryStore()
	st.Replace([]catalog.Book{
		{ISBN: "9786041000001", Title: "Dế Mèn", Author: "Tô Hoài", Copies: 2, Available: 2},
		{ISBN: "9786041000002", Title: "Số Đỏ", Author: "Vũ Trọng Phụng", Copies: 1},
		{ISBN: "9786041000003", Title: "Vũ trụ", Author: "Stephen Hawking", Copies: 3, Available: 3},
	})
	return st
}

// do gửi một request vào h; key rỗng thì không có header X-API-Key.
func do(h http.Handler, method, path, key, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if key != "" {
		req.Header.Set("X-API-Key", key)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestRoutes(t *testing.T) {
	const alice = "k-alice"
	cases := []struct {
		name, method, path, key, body string
		status                        int
		want                          string // chuỗi phải có trong body
		header, headerWant            string // header cần kiểm tra và giá trị của nó
	}{
		{name: "sách 1", method: "GET", path: "/books/1", status: 200,
			want: `{"id":1,"title":"Dế Mèn","author":"Tô Hoài","available":2}`},
		{name: "id không phải số", method: "GET", path: "/books/abc", status: 400},
		{name: "id bằng 0", method: "GET", path: "/books/0", status: 400},
		{name: "id âm", method: "GET", path: "/books/-1", status: 400},
		{name: "không có sách", method: "GET", path: "/books/99", status: 404, want: `{"error":"not found"}`},
		{name: "DELETE bị từ chối", method: "DELETE", path: "/books/1", status: 405,
			header: "Allow", headerWant: "GET, HEAD"},
		{name: "route lạ", method: "GET", path: "/authors", status: 404},
		{name: "GET /books không cần key", method: "GET", path: "/books", status: 200},

		{name: "tạo sách", method: "POST", path: "/books", key: alice, body: `{"ISBN":"9780000000001"}`, status: 201,
			header: "Location", headerWant: "/books/4"},
		{name: "ISBN trùng", method: "POST", path: "/books", key: alice, body: `{"ISBN":"9786041000001"}`, status: 409,
			want: `{"error":"duplicate ISBN"}`},
		{name: "tạo sách, JSON hỏng", method: "POST", path: "/books", key: alice, body: `{`, status: 400},
		{name: "tạo sách không key", method: "POST", path: "/books", body: `{"ISBN":"9780000000001"}`, status: 401},

		{name: "mượn không key", method: "POST", path: "/loans", body: `{"book_id":1}`, status: 401,
			want: `{"error":"unauthorized"}`},
		{name: "mượn sai key", method: "POST", path: "/loans", key: "k-alicf", body: `{"book_id":1}`, status: 401},
		{name: "alice mượn", method: "POST", path: "/loans", key: alice, body: `{"book_id":1}`, status: 201,
			want: `"MemberID":1`},
		{name: "bob mượn", method: "POST", path: "/loans", key: "k-bob", body: `{"book_id":1}`, status: 201,
			want: `"MemberID":2`},
		{name: "mượn sách hết bản", method: "POST", path: "/loans", key: alice, body: `{"book_id":2}`, status: 409,
			want: `{"error":"no copies available"}`},
		{name: "mượn sách không có", method: "POST", path: "/loans", key: alice, body: `{"book_id":99}`, status: 404},
		{name: "mượn, JSON hỏng", method: "POST", path: "/loans", key: alice, body: `x`, status: 400},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := do(newTestAPI(threeBooks()).Routes(), c.method, c.path, c.key, c.body)
			if rec.Code != c.status {
				t.Errorf("status = %d, muốn %d", rec.Code, c.status)
			}
			if !strings.Contains(rec.Body.String(), c.want) {
				t.Errorf("body = %s, muốn chứa %s", rec.Body, c.want)
			}
			if got := rec.Header().Get(c.header); got != c.headerWant {
				t.Errorf("%s = %q, muốn %q", c.header, got, c.headerWant)
			}
		})
	}
}

func TestLoanLimit(t *testing.T) {
	h := newTestAPI(threeBooks()).Routes()
	for i, body := range []string{`{"book_id":1}`, `{"book_id":1}`, `{"book_id":3}`} {
		if rec := do(h, "POST", "/loans", "k-alice", body); rec.Code != http.StatusCreated {
			t.Fatalf("lần %d: status = %d, muốn 201", i+1, rec.Code)
		}
	}
	rec := do(h, "POST", "/loans", "k-alice", `{"book_id":3}`)
	if got := strings.TrimSpace(rec.Body.String()); rec.Code != http.StatusConflict || got != `{"error":"loan limit reached"}` {
		t.Errorf("lần 4: %d %s, muốn 409 loan limit reached", rec.Code, got)
	}
	// Giới hạn tính riêng từng bạn đọc.
	if rec := do(h, "POST", "/loans", "k-bob", `{"book_id":3}`); rec.Code != http.StatusCreated {
		t.Errorf("bob: status = %d, muốn 201", rec.Code)
	}
}

// Nhiều request đồng thời không được mượn quá số bản. Chạy với -race để bắt cả data race.
func TestLoanConcurrent(t *testing.T) {
	st := threeBooks()
	h := newTestAPI(st).Routes()
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() { do(h, "POST", "/loans", "k-alice", `{"book_id":1}`) })
		wg.Go(func() { do(h, "POST", "/loans", "k-bob", `{"book_id":3}`) })
	}
	wg.Wait()
	for _, id := range []int{1, 3} {
		if b, _ := st.Get(id); b.Available != 0 {
			t.Errorf("sách %d còn %d bản, muốn 0", id, b.Available)
		}
	}
}

func TestReloadClearsLoans(t *testing.T) {
	st := threeBooks()
	h := NewHandler(newTestAPI(st), func() (int, error) { return 3, nil })
	for range 3 {
		do(h, "POST", "/loans", "k-alice", `{"book_id":3}`)
	}
	do(h, "POST", "/admin/reload", "", "")
	if rec := do(h, "POST", "/loans", "k-alice", `{"book_id":1}`); rec.Code != http.StatusCreated {
		b, _ := io.ReadAll(rec.Body)
		t.Errorf("mượn sau reload: %d %s, muốn 201", rec.Code, b)
	}
}
