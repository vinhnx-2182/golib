package main

import (
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/vinhnx-2182/golib/internal/catalog"
	"github.com/vinhnx-2182/golib/internal/httpapi"
	"github.com/vinhnx-2182/golib/internal/store"
)

func TestRemoteList(t *testing.T) {
	st := store.NewMemoryStore()
	st.Add(catalog.Book{Title: "Số Đỏ", Author: "Vũ Trọng Phụng", Copies: 1})
	st.Add(catalog.Book{Title: "Go", Author: "Donovan", Copies: 2, Available: 2})
	srv := httptest.NewServer(httpapi.New(st, slog.New(slog.DiscardHandler), nil).Routes())
	defer srv.Close()
	args := []string{"remote-list", "--api", srv.URL}

	var out strings.Builder
	if err := start(t.Context(), args, strings.NewReader(""), &out, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	if want := "1. Số Đỏ (Vũ Trọng Phụng) còn 0\n2. Go (Donovan) còn 2\n"; out.String() != want {
		t.Errorf("output = %q, muốn %q", out.String(), want)
	}

	srv.Close()
	err := start(t.Context(), args, strings.NewReader(""), &out, t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "connection refused") {
		t.Errorf("server tắt: lỗi = %v, muốn chứa \"connection refused\"", err)
	}
}
