package httpapi

import (
	"net/http"

	"github.com/vinhnx-2182/golib/internal/catalog"
)

// adminOrigin là trang quản trị được phép gọi API từ origin khác.
const adminOrigin = "https://admin.golib.example"

// NewHandler là handler đầy đủ của API: các route của a.Routes, thêm POST /admin/reload, tất cả nằm sau
// logging, recoverer và lớp chống CSRF. reload nạp lại catalog và trả số sách; các lần gọi không chồng nhau.
//
// CrossOriginProtection chặn request ghi mà trình duyệt gửi từ site khác (dựa vào Sec-Fetch-Site
// và Origin). GET, HEAD, OPTIONS luôn qua; request không có hai header này (curl) cũng qua,
// nên đây không phải là xác thực.
func NewHandler(a *API, reload func() (int, error)) http.Handler {
	mux := a.Routes()
	mux.HandleFunc("POST /admin/reload", func(w http.ResponseWriter, r *http.Request) {
		n, err := a.reload(reload)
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

// stats trả số đầu sách, tổng số bản còn trên kệ và số phiếu mượn.
func (a *API) stats(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	books, loans := a.Store.List(), len(a.loans)
	a.mu.Unlock()
	available := 0
	for _, b := range books {
		available += b.Available
	}
	writeJSON(w, http.StatusOK, map[string]int{"books": len(books), "available": available, "loans": loans})
}

func (a *API) deleteBook(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	a.mu.Lock() // không xoá xen giữa lúc borrow đọc sách và ghi lại
	ok = a.Store.Delete(id)
	a.mu.Unlock()
	if !ok {
		a.writeError(w, catalog.ErrNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// reload chạy load rồi bỏ mọi phiếu mượn: load cấp lại ID sách và số bản, phiếu cũ sẽ trỏ sai sách.
func (a *API) reload(load func() (int, error)) (int, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	n, err := load()
	if err != nil {
		return 0, err
	}
	a.loans = nil
	return n, nil
}
