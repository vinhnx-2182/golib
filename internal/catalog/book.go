package catalog

import "fmt"

// Book là một đầu sách trên kệ: Copies là tổng số bản, Available là số bản còn cho mượn.
// Mọi trường đều so sánh được nên hai Book so sánh trực tiếp bằng ==.
type Book struct {
	ID        int    `json:"id"`
	ISBN      string `json:"isbn"` // 13 chữ số, duy nhất trong một Catalog
	Title     string `json:"title"`
	Author    string `json:"author,omitempty"`
	Year      int    `json:"year,omitzero"` // năm xuất bản, 0 là không rõ
	Genre     Genre  `json:"genre"`
	Copies    int    `json:"copies"`
	Available int    `json:"available"`
}

// IsAvailable cho biết còn bản nào trên kệ để mượn. Value receiver vì chỉ đọc.
func (b Book) IsAvailable() bool {
	return b.Available > 0
}

// Label trả tên ngắn của sách, ví dụ "Lập trình Go (2024)".
func (b Book) Label() string {
	return fmt.Sprintf("%s (%d)", b.Title, b.Year)
}

// String làm Book thoả fmt.Stringer, ví dụ "#1 Lập trình Go (2024) [Tech] 0/2"
// (số bản còn / tổng số bản). Value receiver nên cả Book lẫn *Book đều là Stringer.
func (b Book) String() string {
	return fmt.Sprintf("#%d %s [%s] %d/%d", b.ID, b.Label(), b.Genre, b.Available, b.Copies)
}

// Borrow giảm số bản còn trên kệ đi một; trả false (và không đổi gì) khi đã hết.
// Pointer receiver vì phải sửa Available của chính cuốn sách người gọi đang giữ.
func (b *Book) Borrow() bool {
	return Borrow(&b.Available)
}

// Return tăng số bản còn trên kệ, không vượt quá Copies.
func (b *Book) Return() {
	Return(&b.Available, b.Copies)
}
