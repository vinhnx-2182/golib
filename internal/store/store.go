package store

import (
	"fmt"

	"github.com/vinhnx-2182/golib/internal/catalog"
)

// BookReader là phần chỉ đọc của kho sách. Hàm nào chỉ cần đọc nên nhận BookReader:
// interface nhỏ giúp test bằng một fake vài dòng thay vì dựng cả kho thật.
type BookReader interface {
	// Get trả sách theo ID; ok == false khi không có.
	Get(id int) (b catalog.Book, ok bool)
	// List trả mọi sách, sắp xếp theo ID tăng dần.
	List() []catalog.Book
}

// BookWriter là phần ghi của kho sách.
type BookWriter interface {
	// Add lưu sách mới, gán ID tăng dần từ 1 và trả sách đã có ID.
	Add(b catalog.Book) catalog.Book
	// Update ghi đè sách có cùng ID; trả false (và không lưu gì) khi ID chưa có.
	Update(b catalog.Book) bool
	// Delete xoá sách theo ID; trả false khi ID không có. ID đã xoá không được cấp lại.
	Delete(id int) bool
}

// Store là hợp đồng lưu trữ sách, ghép từ BookReader và BookWriter bằng embedding interface.
// Code nghiệp vụ chỉ phụ thuộc interface này, nên đổi MemoryStore sang PGStore (Bài 15)
// không phải sửa nơi dùng.
type Store interface {
	BookReader
	BookWriter
}

// CountAvailable đếm số đầu sách còn bản trên kệ trong r (không phải tổng số bản).
func CountAvailable(r BookReader) int {
	n := 0
	for _, b := range r.List() {
		if b.IsAvailable() {
			n++
		}
	}
	return n
}

// Report tóm tắt kho, ví dụ "3 đầu sách, 2 còn trên kệ".
func Report(r BookReader) string {
	return fmt.Sprintf("%d đầu sách, %d còn trên kệ", len(r.List()), CountAvailable(r))
}
