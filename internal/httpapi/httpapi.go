// Package httpapi là HTTP JSON API của GoLib: router, middleware, handler và vòng đời server.
package httpapi

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/vinhnx-2182/golib/internal/catalog"
	"github.com/vinhnx-2182/golib/internal/store"
)

// pingTimeout là thời gian tối đa GET /health chờ kho dữ liệu.
const pingTimeout = 2 * time.Second

// API giữ những thứ các handler dùng chung. Tạo bằng New.
type API struct {
	Store store.Store
	Log   *slog.Logger

	keys map[string]int   // API key -> ID bạn đọc, chỉ đọc sau khi tạo
	now  func() time.Time // test thay bằng giờ cố định

	decode func(http.ResponseWriter, *http.Request, any) error // decodeJSON; test thay bằng decodeJSONv2
}

// New tạo API trên kho st; keys ánh xạ API key sang ID bạn đọc.
func New(st store.Store, log *slog.Logger, keys map[string]int) *API {
	return &API{Store: st, Log: log, keys: keys, now: time.Now, decode: decodeJSON}
}

// Routes khai báo các route của API. Pattern "GET ..." nhận cả HEAD;
// method khác được ServeMux trả 405 kèm header Allow. POST /books, POST /books/import, POST /loans và cả nhánh /admin/ cần API key.
func (a *API) Routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", a.health)
	mux.HandleFunc("GET /books", a.listBooks)
	mux.HandleFunc("GET /books/{id}", a.getBook)
	mux.Handle("POST /books", a.requireKey(http.HandlerFunc(a.createBook)))
	mux.Handle("POST /books/import", a.requireKey(http.HandlerFunc(a.postImport)))
	mux.Handle("POST /loans", a.requireKey(http.HandlerFunc(a.createLoan)))
	mux.HandleFunc("POST /events", a.postEvent)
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

// health trả 503 khi kho dữ liệu không phản hồi trong pingTimeout.
func (a *API) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), pingTimeout)
	defer cancel()
	if err := a.Store.Ping(ctx); err != nil {
		a.Log.Error("ping db", "err", err)
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "degraded", "db": "down"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "db": "up"})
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
	case errors.Is(err, catalog.ErrHasLoans):
		writeErrorJSON(w, http.StatusConflict, catalog.ErrHasLoans.Error())
	case errors.Is(err, catalog.ErrDuplicate):
		writeErrorJSON(w, http.StatusConflict, "duplicate ISBN")
	default:
		a.Log.Error("lỗi không lường trước", "err", err)
		writeErrorJSON(w, http.StatusInternalServerError, "internal error")
	}
}
