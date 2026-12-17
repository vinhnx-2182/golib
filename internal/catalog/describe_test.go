package catalog

import "testing"

func TestDescribe(t *testing.T) {
	eb := EBook{Book: Book{ID: 1, Title: "Lập trình Go", Year: 2024, Genre: Tech, Copies: 2, Available: 2}, FileSizeMB: 12}

	tests := []struct {
		name string
		in   any
		want string
	}{
		{"nil", nil, "nil"},
		{"int", 42, "int 42"},
		{"string", "Go", `string "Go"`},
		{"Genre là Stringer, không phải int", Tech, "Stringer Tech"},
		{"float64 rơi vào default", 3.14, "kiểu khác float64"},
		{"EBook che String của Book", eb, "Stringer #1 Lập trình Go (2024) [Tech] 2/2 [ebook 12MB]"},
		{"Book là Stringer", eb.Book, "Stringer #1 Lập trình Go (2024) [Tech] 2/2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Describe(tt.in); got != tt.want {
				t.Errorf("Describe(%v) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestEBookEmbedding(t *testing.T) {
	eb := EBook{Book: Book{Copies: 2, Available: 2}, FileSizeMB: 12}
	// Borrow là method của *Book, được promote lên EBook; eb là biến nên địa chỉ lấy được.
	if !eb.Borrow() {
		t.Fatal("Borrow() = false, want true")
	}
	if eb.Available != 1 {
		t.Errorf("Available = %d, want 1", eb.Available)
	}
}
