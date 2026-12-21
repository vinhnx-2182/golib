package main

import (
	"errors"
	"fmt"
	"io"

	"github.com/vinhnx-2182/golib/internal/catalog"
)

// validateBad là BẪY nil có kiểu: verr có kiểu *ValidationError và giữ nil, nhưng khi return thành
// interface error thì giá trị là (kiểu *ValidationError, con trỏ nil), nên err != nil dù sách hợp lệ.
// Giữ lại chỉ để minh hoạ; code thật dùng validateOK.
func validateBad(b catalog.Book) error {
	var verr *catalog.ValidationError
	if b.Title == "" {
		verr = &catalog.ValidationError{Field: "Title", Msg: "is empty"}
	}
	return verr
}

// validateOK sửa bẫy: trả nil tường minh khi hợp lệ, chỉ gán lỗi khi có lỗi thật.
func validateOK(b catalog.Book) error {
	if b.Title == "" {
		return &catalog.ValidationError{Field: "Title", Msg: "is empty"}
	}
	return nil
}

// CodeError là lỗi mang mã trạng thái. Error() dùng value receiver nên cả CodeError lẫn *CodeError
// đều là error, nhưng errors.As chỉ khớp đúng kiểu nằm trong chuỗi lỗi: bọc *CodeError mà tìm CodeError thì trượt.
type CodeError struct{ Code int }

func (e CodeError) Error() string { return fmt.Sprintf("code %d", e.Code) }

// demoTrap in kết quả của hai bẫy: nil có kiểu (Bài 5a/5b) và errors.As với value/pointer receiver (Bài 5c).
func demoTrap(out io.Writer) {
	ok := catalog.Book{ISBN: "9786041234567", Title: "Go", Copies: 1, Available: 1}
	fmt.Fprintln(out, "validateBad(sách hợp lệ) == nil:", validateBad(ok) == nil)
	fmt.Fprintln(out, "validateOK(sách hợp lệ) == nil:", validateOK(ok) == nil)

	// Bọc con trỏ: chuỗi lỗi chứa *CodeError, mà đích var ce CodeError cần đúng kiểu CodeError.
	// Gán vào biến kiểu error trước khi bọc: viết thẳng fmt.Errorf("%w", &CodeError{422}) thì
	// go vet (Go 1.27) báo "%w wants operand of error type CodeError, not pointer type *CodeError (defeats errors.Is)".
	var ce CodeError
	var ptrErr error = &CodeError{422}
	wrappedPtr := fmt.Errorf("handler: %w", ptrErr)
	fmt.Fprintln(out, "errors.As(&CodeError{422}, CodeError):", errors.As(wrappedPtr, &ce))

	// Bọc giá trị: chuỗi lỗi chứa CodeError nên khớp.
	wrappedVal := fmt.Errorf("handler: %w", CodeError{422})
	if errors.As(wrappedVal, &ce) {
		fmt.Fprintln(out, "errors.As(CodeError{422}, CodeError): true", ce.Code)
	}
}
