package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCSRF(t *testing.T) {
	cases := []struct {
		name, method, path string
		header             map[string]string
		status, reloads    int
	}{
		{"cross-site", http.MethodPost, "/admin/reload",
			map[string]string{"Sec-Fetch-Site": "cross-site"}, http.StatusForbidden, 0},
		{"same-origin", http.MethodPost, "/admin/reload",
			map[string]string{"Sec-Fetch-Site": "same-origin"}, http.StatusOK, 1},
		{"không header", http.MethodPost, "/admin/reload", nil, http.StatusOK, 1},
		{"cross-site từ origin tin cậy", http.MethodPost, "/admin/reload",
			map[string]string{"Sec-Fetch-Site": "cross-site", "Origin": "https://admin.golib.example"}, http.StatusOK, 1},
		{"GET cross-site không bị chặn", http.MethodGet, "/books",
			map[string]string{"Sec-Fetch-Site": "cross-site"}, http.StatusOK, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			reloads := 0
			a, _ := newTestAPI(t)
			h := NewHandler(a, func(context.Context) (int, error) { reloads++; return 5, nil })
			req := httptest.NewRequest(c.method, c.path, nil)
			for k, v := range c.header {
				req.Header.Set(k, v)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			t.Logf("%s %s: %d", c.method, c.path, rec.Code)
			if rec.Code != c.status {
				t.Errorf("status = %d, muốn %d", rec.Code, c.status)
			}
			if reloads != c.reloads {
				t.Errorf("reload chạy %d lần, muốn %d", reloads, c.reloads)
			}
		})
	}
}

func TestReloadError(t *testing.T) {
	a, _ := newTestAPI(t)
	h := NewHandler(a, func(context.Context) (int, error) { return 0, errors.New("books.csv hỏng") })
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/admin/reload", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, muốn 500", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "books.csv") {
		t.Errorf("body lộ chi tiết lỗi: %s", rec.Body)
	}
}

// Server quản trị chỉ có nhánh /admin/ và dùng chung dữ liệu với server public.
func TestAdminHandler(t *testing.T) {
	a, _ := newTestAPI(t)
	h := NewAdminHandler(a)
	if rec := do(h, "GET", "/books", "k-alice", ""); rec.Code != http.StatusNotFound {
		t.Errorf("GET /books = %d, muốn 404", rec.Code)
	}
	if rec := do(h, "DELETE", "/admin/books/1", "k-alice", ""); rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE /admin/books/1 = %d, muốn 204", rec.Code)
	}
	if rec := do(a.Routes(), "GET", "/books/1", "", ""); rec.Code != http.StatusNotFound {
		t.Errorf("GET /books/1 sau khi xoá = %d, muốn 404", rec.Code)
	}
}
