package httpapi

import "net/http"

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

	csrf := http.NewCrossOriginProtection()
	if err := csrf.AddTrustedOrigin(adminOrigin); err != nil {
		panic(err) // hằng số sai là lỗi lập trình
	}
	return Chain(mux, a.logging, a.recoverer, csrf.Handler)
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
