package httpapi

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/vinhnx-2182/golib/internal/catalog"
	"github.com/vinhnx-2182/golib/internal/store"
)

func TestHealth(t *testing.T) {
	cases := []struct {
		name, method string
		status       int
		header, want string // header cần kiểm tra và giá trị của nó
		body         string
	}{
		{"GET", http.MethodGet, http.StatusOK, "Content-Type", "application/json", `{"status":"ok"}`},
		{"POST bị từ chối", http.MethodPost, http.StatusMethodNotAllowed, "Allow", "GET, HEAD", "Method Not Allowed"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			a, _ := newTestAPI(t)
			a.Routes().ServeHTTP(rec, httptest.NewRequest(c.method, "/health", nil))
			if rec.Code != c.status {
				t.Errorf("status = %d, muốn %d", rec.Code, c.status)
			}
			if got := rec.Header().Get(c.header); got != c.want {
				t.Errorf("%s = %q, muốn %q", c.header, got, c.want)
			}
			if got := strings.TrimSpace(rec.Body.String()); got != c.body {
				t.Errorf("body = %s, muốn %s", got, c.body)
			}
		})
	}
}

func TestBooksOverNetwork(t *testing.T) {
	cases := []struct {
		name  string
		books []catalog.Book
		want  string
	}{
		{"kho rỗng trả mảng rỗng", nil, `[]`},
		{
			"hai sách",
			[]catalog.Book{
				{ISBN: "9786041000002", Title: "Số Đỏ", Author: "Vũ Trọng Phụng", Copies: 1},
				{ISBN: "9786041000005", Title: "Go", Author: "Donovan", Copies: 2, Available: 2},
			},
			`[{"id":1,"isbn":"9786041000002","title":"Số Đỏ","author":"Vũ Trọng Phụng","genre":"fiction","copies":1,"available":0},` +
				`{"id":2,"isbn":"9786041000005","title":"Go","author":"Donovan","genre":"fiction","copies":2,"available":2}]`,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			st := store.NewMemoryStore()
			for _, b := range c.books {
				st.Add(b)
			}
			srv := httptest.NewServer(New(st, slog.New(slog.DiscardHandler), nil).Routes())
			defer srv.Close()

			resp, err := srv.Client().Get(srv.URL + "/books")
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			body, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatal(err)
			}
			if resp.StatusCode != http.StatusOK {
				t.Errorf("status = %s, muốn 200", resp.Status)
			}
			if got := strings.TrimSpace(string(body)); got != c.want {
				t.Errorf("body = %s\nmuốn %s", got, c.want)
			}
		})
	}
}

func TestRun(t *testing.T) {
	t.Run("huỷ ctx thì tắt êm", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
		defer cancel()
		if err := Run(ctx, NewServer("127.0.0.1:0", http.NotFoundHandler())); err != nil {
			t.Errorf("Run = %v, muốn nil", err)
		}
	})
	t.Run("cổng đã bị chiếm thì trả lỗi", func(t *testing.T) {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		defer ln.Close()
		if err := Run(t.Context(), NewServer(ln.Addr().String(), http.NotFoundHandler())); err == nil {
			t.Error("Run = nil, muốn lỗi")
		}
	})
}
