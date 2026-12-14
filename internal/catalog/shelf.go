package catalog

import "iter"

// OnShelf trả iterator duyệt các sách còn bản cho mượn (Available > 0), theo thứ tự trong books.
func OnShelf(books []Book) iter.Seq[Book] {
	return func(yield func(Book) bool) {
		for _, b := range books {
			if b.Available <= 0 {
				continue
			}
			if !yield(b) {
				return // thân vòng lặp đã break: phải dừng, không được gọi yield nữa
			}
		}
	}
}

// Indexed trả iterator duyệt (số thứ tự bắt đầu từ 1, tên sách) của từng sách trong books.
func Indexed(books []Book) iter.Seq2[int, string] {
	return func(yield func(int, string) bool) {
		for i, b := range books {
			if !yield(i+1, b.Title) {
				return
			}
		}
	}
}
