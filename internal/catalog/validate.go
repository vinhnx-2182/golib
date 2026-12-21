package catalog

import "errors"

// ValidationError là lỗi của một trường dữ liệu. Dùng pointer receiver nên chỉ *ValidationError
// là error; vì thế errors.AsType phải nhắm vào *ValidationError.
type ValidationError struct {
	Field string
	Msg   string
}

func (e *ValidationError) Error() string {
	return e.Field + ": " + e.Msg
}

// Validate kiểm tra dữ liệu sách và gom mọi lỗi bằng errors.Join (nil khi hợp lệ),
// nên người dùng thấy hết các trường sai một lượt thay vì sửa từng lỗi một.
func (b Book) Validate() error {
	var errs []error
	if !isISBN13(b.ISBN) {
		errs = append(errs, &ValidationError{"ISBN", "must have 13 digits"})
	}
	if b.Title == "" {
		errs = append(errs, &ValidationError{"Title", "is empty"})
	}
	if b.Copies < 1 {
		errs = append(errs, &ValidationError{"Copies", "must be >= 1"})
	}
	if b.Available < 0 || b.Available > b.Copies {
		errs = append(errs, &ValidationError{"Available", "must be in [0, Copies]"})
	}
	return errors.Join(errs...)
}

// FirstValidationError lấy lỗi trường đầu tiên trong err (kể cả khi err là kết quả của errors.Join).
func FirstValidationError(err error) (*ValidationError, bool) {
	return errors.AsType[*ValidationError](err)
}

// isISBN13 kiểm tra s gồm đúng 13 chữ số (chưa kiểm tra số kiểm tra của ISBN).
func isISBN13(s string) bool {
	if len(s) != 13 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

var _ error = (*ValidationError)(nil)
