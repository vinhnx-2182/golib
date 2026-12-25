// Package httpapi là HTTP JSON API của GoLib: router, middleware, handler và vòng đời server.
package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/vinhnx-2182/golib/internal/catalog"
	"github.com/vinhnx-2182/golib/internal/store"
)

// API giữ những thứ các handler dùng chung. Tạo bằng New.
type API struct {
	Store store.Store
	Log   *slog.Logger

	keys map[string]int // API key -> ID bạn đọc, chỉ đọc sau khi tạo

	// mu bảo vệ loans và làm các bước "kiểm tra rồi ghi" trên Store thành nguyên tử
	// (trùng ISBN, còn bản, giới hạn mượn): từng method của Store chỉ khoá riêng lẻ.
	mu    sync.Mutex
	loans []catalog.Loan
}

// New tạo API trên kho st; keys ánh xạ API key sang ID bạn đọc.
func New(st store.Store, log *slog.Logger, keys map[string]int) *API {
	return &API{Store: st, Log: log, keys: keys}
}

// Routes khai báo các route của API. Pattern "GET ..." nhận cả HEAD;
// method khác được ServeMux trả 405 kèm header Allow. Hai route ghi và cả nhánh /admin/ cần API key.
func (a *API) Routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", a.health)
	mux.HandleFunc("GET /books", a.listBooks)
	mux.HandleFunc("GET /books/{id}", a.getBook)
	mux.Handle("POST /books", a.requireKey(http.HandlerFunc(a.createBook)))
	mux.Handle("POST /loans", a.requireKey(http.HandlerFunc(a.createLoan)))
	mux.Handle("/admin/", a.adminRoutes())

	// Route tạm để thử tắt êm: request đang chạy phải xong trước khi server thoát.
	mux.HandleFunc("GET /debug/slow", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(3 * time.Second)
		io.WriteString(w, "done\n")
	})
	mux.HandleFunc("GET /debug/panic", debugPanic)
	return mux
}

// debugPanic là route tạm để thử middleware recoverer.
func debugPanic(http.ResponseWriter, *http.Request) { panic("boom") }

func (a *API) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// writeError ánh xạ lỗi nghiệp vụ sang mã HTTP. Lỗi lạ chỉ ghi log, không lộ chi tiết cho client.
func (a *API) writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, catalog.ErrNotFound):
		writeErrorJSON(w, http.StatusNotFound, catalog.ErrNotFound.Error())
	case errors.Is(err, catalog.ErrNoCopies):
		writeErrorJSON(w, http.StatusConflict, catalog.ErrNoCopies.Error())
	case errors.Is(err, catalog.ErrLimitReached):
		writeErrorJSON(w, http.StatusConflict, catalog.ErrLimitReached.Error())
	case errors.Is(err, catalog.ErrDuplicate):
		writeErrorJSON(w, http.StatusConflict, "duplicate ISBN")
	default:
		a.Log.Error("lỗi không lường trước", "err", err)
		writeErrorJSON(w, http.StatusInternalServerError, "internal error")
	}
}

// writeErrorJSON trả {"error": msg} với mã status.
func writeErrorJSON(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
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
