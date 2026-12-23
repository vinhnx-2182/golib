// Package httpapi là HTTP JSON API của GoLib: router, handler và vòng đời server.
package httpapi

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/vinhnx-2182/golib/internal/catalog"
	"github.com/vinhnx-2182/golib/internal/store"
)

// bookJSON là phần của catalog.Book mà API trả ra.
type bookJSON struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Author    string `json:"author"`
	Available int    `json:"available"`
}

// NewMux khai báo các route của API trên kho st. Pattern "GET ..." nhận cả HEAD;
// method khác được ServeMux trả 405 kèm header Allow.
func NewMux(st store.Store) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /books", func(w http.ResponseWriter, r *http.Request) {
		// Map trả slice khác nil nên kho rỗng cho [] chứ không phải null.
		writeJSON(w, http.StatusOK, catalog.Map(st.List(), func(b catalog.Book) bookJSON {
			return bookJSON{ID: b.ID, Title: b.Title, Author: b.Author, Available: b.Available}
		}))
	})
	// Route tạm để thử tắt êm: request đang chạy phải xong trước khi server thoát.
	mux.HandleFunc("GET /debug/slow", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(3 * time.Second)
		io.WriteString(w, "done\n")
	})
	return mux
}

// writeJSON trả v dạng JSON với mã status. Encode trước khi ghi header để khi lỗi còn đổi được sang 500.
func writeJSON(w http.ResponseWriter, status int, v any) {
	body, err := json.Marshal(v)
	if err != nil {
		slog.Error("encode JSON", "err", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(append(body, '\n')) // lỗi ghi nghĩa là client đã ngắt, không còn ai để báo
}
