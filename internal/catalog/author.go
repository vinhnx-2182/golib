package catalog

import (
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

// NormalizeAuthor viết hoa chữ cái đầu mỗi từ trong tên tác giả theo quy tắc tiếng Việt,
// ví dụ "nguyễn nhật ánh" thành "Nguyễn Nhật Ánh".
func NormalizeAuthor(name string) string {
	return cases.Title(language.Vietnamese).String(name)
}
