package httpapi

import (
	"context"
	"net/http"
)

// adminOrigin là trang quản trị được phép gọi API từ origin khác.
const adminOrigin = "https://admin.golib.example"

// NewHandler là handler đầy đủ của API: các route của a.Routes, thêm POST /admin/reload, tất cả nằm sau
// logging, recoverer và lớp chống CSRF. reload nạp catalog và trả số sách đã nạp; nó có thể bị gọi đồng thời.
//
// CrossOriginProtection chặn request ghi mà trình duyệt gửi từ site khác (dựa vào Sec-Fetch-Site
// và Origin). GET, HEAD, OPTIONS luôn qua; request không có hai header này (curl) cũng qua,
// nên đây không phải là xác thực.
func NewHandler(a *API, reload func(context.Context) (int, error)) http.Handler {
	mux := a.Routes()
	mux.HandleFunc("POST /admin/reload", func(w http.ResponseWriter, r *http.Request) {
		n, err := reload(r.Context())
		if err != nil {
			a.Log.Error("nạp lại catalog", "err", err) // chi tiết chỉ ghi log, không lộ cho client
			writeErrorJSON(w, http.StatusInternalServerError, "reload failed")
			return
		}
		writeJSON(w, http.StatusOK, map[string]int{"books": n})
	})

	return a.wrap(mux)
}

// NewAdminHandler là handler của server quản trị nội bộ: chỉ có nhánh /admin/, cùng middleware với NewHandler.
func NewAdminHandler(a *API) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/admin/", a.adminRoutes())
	return a.wrap(mux)
}

// wrap bọc h bằng các middleware chung cho mọi router.
func (a *API) wrap(h http.Handler) http.Handler {
	csrf := http.NewCrossOriginProtection()
	if err := csrf.AddTrustedOrigin(adminOrigin); err != nil {
		panic(err) // hằng số sai là lỗi lập trình
	}
	return Chain(h, a.logging, a.recoverer, csrf.Handler)
}

// adminRoutes là mux con gắn vào /admin/. StripPrefix bỏ "/admin" trước khi mux con khớp route;
// requireKey bọc cả mux nên thiếu key thì mọi đường dẫn đều trả 401, kể cả đường dẫn không tồn tại.
func (a *API) adminRoutes() http.Handler {
	admin := http.NewServeMux()
	admin.HandleFunc("GET /stats", a.stats)
	admin.HandleFunc("DELETE /books/{id}", a.deleteBook)
	return http.StripPrefix("/admin", a.requireKey(admin))
}

func (a *API) stats(w http.ResponseWriter, r *http.Request) {
	st, err := a.Store.Stats(r.Context())
	if err != nil {
		a.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, st)
}

func (a *API) deleteBook(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := a.Store.DeleteBook(r.Context(), id); err != nil {
		a.writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
