package httpapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/vinhnx-2182/golib/internal/catalog"
)

// booksJSON tạo mảng JSON gồm n sách hợp lệ, ISBN không trùng.
func booksJSON(n int) []byte {
	var buf bytes.Buffer
	buf.WriteByte('[')
	for i := range n {
		if i > 0 {
			buf.WriteByte(',')
		}
		fmt.Fprintf(&buf, `{"isbn":"979%010d","title":"Sách %d","author":"Tác giả","year":2020,"genre":"tech","copies":2}`, i, i)
	}
	buf.WriteByte(']')
	return buf.Bytes()
}

func TestImport(t *testing.T) {
	const ok = `{"isbn":"9790000000001","title":"A","copies":1}`
	cases := []struct {
		name, body string
		status     int
		want       string
		added      int // số sách thêm vào kho
	}{
		{"100.000 sách", string(booksJSON(100_000)), 200, `{"imported":100000}`, 100_000},
		{"mảng rỗng", `[]`, 200, `{"imported":0}`, 0},
		{"phần tử thứ hai có khoá lạ", `[` + ok + `,{"id":"x"}]`, 400, `{"error":"phần tử 1: unknown field \"id\""}`, 0},
		{"phần tử thứ hai sai kiểu", `[` + ok + `,{"copies":"x"}]`, 400, `{"error":"phần tử 1: trường \"copies\"`, 0},
		{"phần tử thứ hai vi phạm quy tắc", `[` + ok + `,{"isbn":"1","title":"B","copies":0}]`, 400,
			`{"error":"phần tử 1: copies phải từ 1 trở lên; isbn phải gồm đúng 13 chữ số"}`, 0},
		{"thể loại lạ", `[{"genre":"x"}]`, 400, `{"error":"phần tử 0: genre`, 0},
		{"trùng trong file", `[` + ok + `,` + ok + `]`, 400, `{"error":"phần tử 1: duplicate ISBN"}`, 0},
		{"trùng với kho", `[{"isbn":"9786041000001","title":"A","copies":1}]`, 400, `{"error":"phần tử 0: duplicate ISBN"}`, 0},
		{"không phải mảng", ok, 400, "mảng JSON", 0},
		{"thiếu dấu đóng mảng", `[` + ok, 400, "phần tử 1: JSON", 0},
		{"cắt ngay sau dấu mở mảng", `[`, 400, "phần tử 0: JSON", 0},
		{"cắt giữa phần tử", `[{"isbn":`, 400, "phần tử 0: JSON", 0},
		{"đóng mảng sai dấu", `[` + ok + `}`, 400, "JSON sai cú pháp", 0},
		{"dữ liệu thừa", `[]{}`, 400, "một giá trị", 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a, _ := newTestAPI(t)
			before, _ := a.Store.Stats(t.Context())
			rec := do(a.Routes(), "POST", "/books/import", "k-alice", c.body)
			if rec.Code != c.status || !strings.Contains(rec.Body.String(), c.want) {
				t.Errorf("trả %d %s, muốn %d chứa %s", rec.Code, rec.Body, c.status, c.want)
			}
			after, _ := a.Store.Stats(t.Context())
			if added := after.Books - before.Books; added != c.added {
				t.Errorf("thêm %d sách, muốn %d", added, c.added)
			}
		})
	}
	t.Run("không key", func(t *testing.T) {
		a, _ := newTestAPI(t)
		if rec := do(a.Routes(), "POST", "/books/import", "", `[]`); rec.Code != http.StatusUnauthorized {
			t.Errorf("status = %d, muốn 401", rec.Code)
		}
	})
	t.Run("sai Content-Type", func(t *testing.T) {
		a, _ := newTestAPI(t)
		req := httptest.NewRequest("POST", "/books/import", strings.NewReader(`[]`))
		req.Header.Set("X-API-Key", "k-alice")
		rec := httptest.NewRecorder()
		a.Routes().ServeHTTP(rec, req)
		if rec.Code != http.StatusUnsupportedMediaType {
			t.Errorf("status = %d, muốn 415", rec.Code)
		}
	})
	t.Run("quá 50 MiB", func(t *testing.T) {
		a, _ := newTestAPI(t)
		rec := do(a.Routes(), "POST", "/books/import", "k-alice", `[]`+strings.Repeat(" ", maxImport))
		if rec.Code != http.StatusRequestEntityTooLarge {
			t.Errorf("trả %d %s, muốn 413", rec.Code, rec.Body)
		}
	})
}

// Chạm giới hạn ở giữa mảng cũng phải nhận ra *http.MaxBytesError (413), dù ở đầu hay giữa phần tử.
func TestImportLimitInside(t *testing.T) {
	data := booksJSON(3)
	for limit := range int64(len(data)) {
		r := http.MaxBytesReader(nil, io.NopCloser(bytes.NewReader(data)), limit)
		_, err := importBooks(r, func(catalog.Book) {})
		if _, ok := errors.AsType[*http.MaxBytesError](err); !ok {
			t.Errorf("giới hạn %d byte: lỗi = %v, muốn *http.MaxBytesError", limit, err)
		}
	}
}

// BenchmarkImport so đọc từng phần tử với đọc cả body rồi Unmarshal, cùng 100.000 sách.
// Sách đọc xong thì bỏ, nên B/op là chi phí của riêng việc đọc JSON.
func BenchmarkImport(b *testing.B) {
	data := booksJSON(100_000)
	b.Run("stream", func(b *testing.B) {
		b.SetBytes(int64(len(data)))
		b.ReportAllocs()
		for b.Loop() {
			if n, err := importBooks(bytes.NewReader(data), func(catalog.Book) {}); err != nil || n != 100_000 {
				b.Fatal(n, err)
			}
		}
	})
	b.Run("readall", func(b *testing.B) {
		b.SetBytes(int64(len(data)))
		b.ReportAllocs()
		for b.Loop() {
			body, err := io.ReadAll(bytes.NewReader(data))
			if err != nil {
				b.Fatal(err)
			}
			var reqs []createBookReq
			if err := json.Unmarshal(body, &reqs); err != nil || len(reqs) != 100_000 {
				b.Fatal(len(reqs), err)
			}
		}
	})
}
