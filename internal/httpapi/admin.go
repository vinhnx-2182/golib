package httpapi

import (
	"log/slog"
	"net/http"

	"github.com/vinhnx-2182/golib/internal/store"
)

// adminOrigin là trang quản trị được phép gọi API từ origin khác.
const adminOrigin = "https://admin.golib.example"

// NewHandler là handler đầy đủ của API: các route của NewMux, thêm POST /admin/reload, tất cả nằm sau
// lớp chống CSRF. reload nạp lại catalog và trả số sách; nó có thể bị gọi đồng thời.
//
// CrossOriginProtection chặn request ghi mà trình duyệt gửi từ site khác (dựa vào Sec-Fetch-Site
// và Origin). GET, HEAD, OPTIONS luôn qua; request không có hai header này (curl) cũng qua,
// nên đây không phải là xác thực.
func NewHandler(st store.Store, reload func() (int, error)) http.Handler {
	mux := NewMux(st)
	mux.HandleFunc("POST /admin/reload", func(w http.ResponseWriter, r *http.Request) {
		n, err := reload()
		if err != nil {
			slog.Error("nạp lại catalog", "err", err) // chi tiết chỉ ghi log, không lộ cho client
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "reload failed"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]int{"books": n})
	})

	csrf := http.NewCrossOriginProtection()
	if err := csrf.AddTrustedOrigin(adminOrigin); err != nil {
		panic(err) // hằng số sai là lỗi lập trình
	}
	return csrf.Handler(mux)
}
