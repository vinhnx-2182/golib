package catalog

import "testing"

func TestNormalizeAuthor(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"chữ thường có dấu", "nguyễn nhật ánh", "Nguyễn Nhật Ánh"},
		{"chữ hoa toàn bộ", "NGUYỄN NHẬT ÁNH", "Nguyễn Nhật Ánh"},
		{"đã chuẩn", "Tô Hoài", "Tô Hoài"},
		{"rỗng", "", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := NormalizeAuthor(c.in); got != c.want {
				t.Errorf("NormalizeAuthor(%q) = %q, want %q", c.in, got, c.want)
			}
		})
	}
}

func TestNormalize(t *testing.T) {
	if got, want := normalize("  Lập trình   Go "), "Lập trình Go"; got != want {
		t.Errorf("normalize = %q, want %q", got, want)
	}
}
