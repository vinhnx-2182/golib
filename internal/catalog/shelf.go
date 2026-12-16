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

// OnShelfList trả slice mới gồm các sách còn bản cho mượn (Available > 0), theo thứ tự trong books.
// Kết quả được cấp phát riêng: không dùng chung mảng nền với books nên không sửa đầu vào.
// (Lọc tại chỗ bằng out := books[:0] thì append ghi đè lên chính mảng của books.)
func OnShelfList(books []Book) []Book {
	out := make([]Book, 0, len(books))
	for _, b := range books {
		if b.Available > 0 {
			out = append(out, b)
		}
	}
	return out
}
