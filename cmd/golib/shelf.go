package main

import "github.com/vinhnx-2182/golib/internal/catalog"

// Shelf là một kệ sách: slice Book có thêm method.
type Shelf []catalog.Book

// Filter giữ các sách thoả keep. Method thường: kiểu kết quả Shelf cố định.
func (s Shelf) Filter(keep func(catalog.Book) bool) Shelf {
	var out Shelf
	for _, b := range s {
		if keep(b) {
			out = append(out, b)
		}
	}
	return out
}

// Map là generic method (Go 1.27): T là tham số kiểu riêng của method, nên cùng một kệ
// lấy ra được []string (tiêu đề) hay []int (năm). Method không có tham số kiểu thì không làm được.
func (s Shelf) Map[T any](f func(catalog.Book) T) []T {
	out := make([]T, 0, len(s))
	for _, b := range s {
		out = append(out, f(b))
	}
	return out
}
