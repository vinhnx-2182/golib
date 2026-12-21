package catalog

import (
	"strings"
	"testing"
)

func TestBookValidate(t *testing.T) {
	good := Book{ISBN: "9786041234567", Title: "Go", Copies: 2, Available: 1}

	t.Run("sách hợp lệ", func(t *testing.T) {
		if err := good.Validate(); err != nil {
			t.Errorf("Validate() = %v, muốn nil", err)
		}
	})

	t.Run("sai ba trường, gom đủ ba lỗi theo thứ tự", func(t *testing.T) {
		bad := Book{ISBN: "123", Title: "", Copies: 2, Available: 5}
		err := bad.Validate()
		if err == nil {
			t.Fatal("Validate() = nil, muốn lỗi")
		}
		want := "ISBN: must have 13 digits\nTitle: is empty\nAvailable: must be in [0, Copies]"
		if got := err.Error(); got != want {
			t.Errorf("Validate() = %q, muốn %q", got, want)
		}
		first, ok := FirstValidationError(err)
		if !ok || first.Field != "ISBN" {
			t.Errorf("FirstValidationError = %v, %v; muốn trường ISBN", first, ok)
		}
	})

	cases := []struct {
		name  string
		mod   func(b *Book)
		field string
	}{
		{"ISBN có chữ", func(b *Book) { b.ISBN = "97860412345ab" }, "ISBN"},
		{"ISBN dài 14", func(b *Book) { b.ISBN = "97860412345678" }, "ISBN"},
		{"Copies = 0", func(b *Book) { b.Copies = 0; b.Available = 0 }, "Copies"},
		{"Available âm", func(b *Book) { b.Available = -1 }, "Available"},
		{"Available > Copies", func(b *Book) { b.Available = 3 }, "Available"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			b := good
			c.mod(&b)
			err := b.Validate()
			if err == nil || !strings.HasPrefix(err.Error(), c.field+":") {
				t.Errorf("Validate() = %v, muốn lỗi trường %s", err, c.field)
			}
		})
	}
}
