package catalog

// Book là một đầu sách trên kệ: Copies là tổng số bản, Available là số bản còn cho mượn.
type Book struct {
	ISBN      string
	Title     string
	Copies    int
	Available int
}
