package httpapi

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

// ChiRoutes là bản dùng chi của Routes, cùng handler và đã bọc sẵn middleware chung, để so sánh hai router.
// Handler dùng lại được nguyên vẹn vì chi cũng ghi tham số vào r.PathValue.
//
// Khác ServeMux: r.Get chỉ nhận GET nên HEAD trả 405 và Allow không có HEAD; body của 405 rỗng.
func (a *API) ChiRoutes() http.Handler {
	r := chi.NewRouter()
	r.Use(a.wrap) // chi chạy middleware của router gốc cả khi không khớp route nào

	r.Get("/health", a.health)
	r.Get("/books", a.listBooks)
	r.Get("/books/{id}", a.getBook)
	r.Group(func(r chi.Router) {
		r.Use(a.requireKey)
		r.Post("/books", a.createBook)
		r.Post("/books/import", a.postImport)
		r.Post("/loans", a.createLoan)
	})
	r.Post("/events", a.postEvent)
	r.Route("/admin", func(r chi.Router) { // tự bỏ tiền tố, không cần StripPrefix
		r.Use(a.requireKey)
		r.Get("/stats", a.stats)
		r.Delete("/books/{id}", a.deleteBook)
	})
	r.Get("/debug/panic", debugPanic)
	return r
}
