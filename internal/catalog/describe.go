package catalog

import "fmt"

// Describe mô tả giá trị v theo kiểu động của nó bằng type switch.
// Thứ tự nhánh quan trọng: switch chọn nhánh khớp đầu tiên, nên fmt.Stringer đứng sau
// các kiểu cụ thể và trước default.
func Describe(v any) string {
	switch x := v.(type) {
	case nil:
		return "nil"
	case int:
		return fmt.Sprintf("int %d", x)
	case string:
		return fmt.Sprintf("string %q", x)
	case fmt.Stringer:
		return "Stringer " + x.String()
	default:
		return fmt.Sprintf("kiểu khác %T", x)
	}
}

// EBook là sách điện tử: nhúng Book nên có sẵn mọi trường và method của Book
// (Borrow, Available, ...), thêm dung lượng file.
type EBook struct {
	Book
	FileSizeMB int
}

// String che String của Book (shadowing): in thông tin Book rồi thêm dung lượng.
func (e EBook) String() string {
	return fmt.Sprintf("%s [ebook %dMB]", e.Book, e.FileSizeMB)
}
