package catalog

// Book là một đầu sách trên kệ: Copies là tổng số bản, Available là số bản còn cho mượn.
// Mọi trường đều so sánh được nên hai Book so sánh trực tiếp bằng ==.
type Book struct {
	ID        int
	ISBN      string // 13 chữ số, duy nhất trong một Catalog
	Title     string
	Author    string
	Year      int // năm xuất bản
	Genre     Genre
	Copies    int
	Available int
}
