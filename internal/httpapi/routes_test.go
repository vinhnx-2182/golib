package httpapi

import (
	"bytes"
	"cmp"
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

// newTestAPI tạo API có dữ liệu cố định: 3 sách ID 1–3 (sách 2 đã hết bản) và hai key của bài tập.
// Log dạng text ghi vào buffer trả về; chỉ đọc buffer khi các request đã xong.
func newTestAPI(t *testing.T) (*API, *bytes.Buffer) {
	t.Helper()
	st := store.NewMemoryStore()
	st.Replace([]catalog.Book{
		{ISBN: "9786041000001", Title: "Dế Mèn", Author: "Tô Hoài", Copies: 2, Available: 2},
		{ISBN: "9786041000002", Title: "Số Đỏ", Author: "Vũ Trọng Phụng", Copies: 1},
		{ISBN: "9786041000003", Title: "Vũ trụ", Author: "Stephen Hawking", Copies: 3, Available: 3},
	})
	var buf bytes.Buffer
	return New(st, slog.New(slog.NewTextHandler(&buf, nil)), map[string]int{"k-alice": 1, "k-bob": 2}), &buf
}

// do gửi một request vào h, body khác rỗng thì kèm Content-Type JSON; key rỗng thì không có header X-API-Key.
func do(h http.Handler, method, path, key, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if key != "" {
		req.Header.Set("X-API-Key", key)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// TestRoutes chạy cùng một bảng trên hai router. chiStatus và chiHeader chỉ điền ở case mà chi
// cho kết quả khác ServeMux.
func TestRoutes(t *testing.T) {
	const alice = "k-alice"
	cases := []struct {
		name, method, path, key, body string
		status                        int
		want                          string // chuỗi phải có trong body
		header, headerWant            string // header cần kiểm tra và giá trị của nó
		chiStatus                     int
		chiHeader                     string
	}{
		{name: "sách 1", method: "GET", path: "/books/1", status: 200,
			want: `{"id":1,"isbn":"9786041000001","title":"Dế Mèn","author":"Tô Hoài","genre":"fiction","copies":2,"available":2}`},
		{name: "id không phải số", method: "GET", path: "/books/abc", status: 400},
		{name: "id bằng 0", method: "GET", path: "/books/0", status: 400},
		{name: "id âm", method: "GET", path: "/books/-1", status: 400},
		{name: "không có sách", method: "GET", path: "/books/99", status: 404, want: `{"error":"not found"}`},
		{name: "DELETE bị từ chối", method: "DELETE", path: "/books/1", status: 405,
			header: "Allow", headerWant: "GET, HEAD", chiHeader: "GET"}, // chi: Allow không có HEAD
		{name: "HEAD sách 1", method: "HEAD", path: "/books/1", status: 200,
			chiStatus: 405}, // chi: r.Get không nhận HEAD
		{name: "route lạ", method: "GET", path: "/authors", status: 404},
		{name: "GET /books không cần key", method: "GET", path: "/books", status: 200},

		{name: "tạo sách", method: "POST", path: "/books", key: alice, body: `{"isbn":"9780000000001","title":"Go","copies":1}`, status: 201,
			header: "Location", headerWant: "/books/4"},
		{name: "ISBN trùng", method: "POST", path: "/books", key: alice, body: `{"isbn":"9786041000001","title":"Go","copies":1}`, status: 409,
			want: `{"error":"duplicate ISBN"}`},
		{name: "tạo sách, JSON hỏng", method: "POST", path: "/books", key: alice, body: `{`, status: 400},
		{name: "tạo sách không key", method: "POST", path: "/books", body: `{"isbn":"9780000000001","title":"Go","copies":1}`, status: 401},

		{name: "mượn không key", method: "POST", path: "/loans", body: `{"book_id":1}`, status: 401,
			want: `{"error":"unauthorized"}`},
		{name: "mượn sai key", method: "POST", path: "/loans", key: "k-alicf", body: `{"book_id":1}`, status: 401},
		{name: "alice mượn", method: "POST", path: "/loans", key: alice, body: `{"book_id":1}`, status: 201,
			want: `"member_id":1`},
		{name: "bob mượn", method: "POST", path: "/loans", key: "k-bob", body: `{"book_id":1}`, status: 201,
			want: `"member_id":2`},
		{name: "mượn sách hết bản", method: "POST", path: "/loans", key: alice, body: `{"book_id":2}`, status: 409,
			want: `{"error":"no copies available"}`},
		{name: "mượn sách không có", method: "POST", path: "/loans", key: alice, body: `{"book_id":99}`, status: 404},
		{name: "mượn, JSON hỏng", method: "POST", path: "/loans", key: alice, body: `x`, status: 400},

		{name: "sự kiện", method: "POST", path: "/events", body: `{"type":"loan.returned","data":{"loan_id":42}}`, status: 200,
			want: `{"result":"trả phiếu 42"}`},

		{name: "admin stats", method: "GET", path: "/admin/stats", key: alice, status: 200,
			want: `{"available":5,"books":3,"loans":0}`},
		{name: "admin stats không key", method: "GET", path: "/admin/stats", status: 401},
		{name: "POST admin stats", method: "POST", path: "/admin/stats", key: alice, status: 405,
			header: "Allow", headerWant: "GET, HEAD", chiHeader: "GET"}, // chi: Allow không có HEAD
		{name: "admin route lạ", method: "GET", path: "/admin/x", key: alice, status: 404},
		{name: "admin xoá sách", method: "DELETE", path: "/admin/books/1", key: alice, status: 204},
		{name: "admin xoá sách không có", method: "DELETE", path: "/admin/books/99", key: alice, status: 404},
		{name: "admin xoá id sai", method: "DELETE", path: "/admin/books/abc", key: alice, status: 400},
		{name: "admin xoá không key", method: "DELETE", path: "/admin/books/1", status: 401},

		{name: "panic", method: "GET", path: "/debug/panic", status: 500, want: `{"error":"internal error"}`},
	}
	routers := []struct {
		name  string
		build func(*API) http.Handler
	}{
		{"std", func(a *API) http.Handler { return a.wrap(a.Routes()) }},
		{"chi", (*API).ChiRoutes},
	}
	for _, rt := range routers {
		for _, c := range cases {
			t.Run(rt.name+"/"+c.name, func(t *testing.T) {
				status, headerWant := c.status, c.headerWant
				if rt.name == "chi" {
					status, headerWant = cmp.Or(c.chiStatus, status), cmp.Or(c.chiHeader, headerWant)
				}
				a, _ := newTestAPI(t)
				rec := do(rt.build(a), c.method, c.path, c.key, c.body)
				if rec.Code != status {
					t.Errorf("status = %d, muốn %d", rec.Code, status)
				}
				if !strings.Contains(rec.Body.String(), c.want) {
					t.Errorf("body = %s, muốn chứa %s", rec.Body, c.want)
				}
				if got := rec.Header().Get(c.header); got != headerWant {
					t.Errorf("%s = %q, muốn %q", c.header, got, headerWant)
				}
			})
		}
	}
}

func TestLoanLimit(t *testing.T) {
	a, _ := newTestAPI(t)
	h := a.Routes()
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
	a, _ := newTestAPI(t)
	h := a.Routes()
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() { do(h, "POST", "/loans", "k-alice", `{"book_id":1}`) })
		wg.Go(func() { do(h, "POST", "/loans", "k-bob", `{"book_id":3}`) })
	}
	wg.Wait()
	for _, id := range []int{1, 3} {
		if b, _ := a.Store.Get(id); b.Available != 0 {
			t.Errorf("sách %d còn %d bản, muốn 0", id, b.Available)
		}
	}
}

func TestReloadClearsLoans(t *testing.T) {
	a, _ := newTestAPI(t)
	h := NewHandler(a, func() (int, error) { return 3, nil })
	for range 3 {
		do(h, "POST", "/loans", "k-alice", `{"book_id":3}`)
	}
	do(h, "POST", "/admin/reload", "", "")
	if rec := do(h, "POST", "/loans", "k-alice", `{"book_id":1}`); rec.Code != http.StatusCreated {
		b, _ := io.ReadAll(rec.Body)
		t.Errorf("mượn sau reload: %d %s, muốn 201", rec.Code, b)
	}
}
