package main

import (
	"errors"
	"fmt"
	"testing"

	"github.com/vinhnx-2182/golib/internal/catalog"
)

// Test bảo vệ chống tái phát bẫy nil có kiểu: sách hợp lệ phải cho err == nil thật sự.
func TestValidateOK(t *testing.T) {
	ok := catalog.Book{ISBN: "9786041234567", Title: "Go", Copies: 1, Available: 1}
	if err := validateOK(ok); err != nil {
		t.Errorf("validateOK(sách hợp lệ) = %v, muốn nil", err)
	}
	bad := ok
	bad.Title = ""
	if _, found := errors.AsType[*catalog.ValidationError](validateOK(bad)); !found {
		t.Error("validateOK(sách thiếu Title) phải trả *ValidationError")
	}
}

// Tài liệu hoá bẫy: validateBad trả interface khác nil dù giữ con trỏ nil.
func TestValidateBadIsTypedNil(t *testing.T) {
	ok := catalog.Book{ISBN: "9786041234567", Title: "Go", Copies: 1, Available: 1}
	if validateBad(ok) == nil {
		t.Error("validateBad(sách hợp lệ) == nil; bẫy đã biến mất?")
	}
}

func TestCodeErrorAs(t *testing.T) {
	var ce CodeError
	var ptrErr error = &CodeError{422} // gán biến kiểu error để go vet không chặn dòng %w
	if errors.As(fmt.Errorf("w: %w", ptrErr), &ce) {
		t.Error("errors.As(*CodeError bọc, CodeError) = true, muốn false")
	}
	if !errors.As(fmt.Errorf("w: %w", CodeError{422}), &ce) || ce.Code != 422 {
		t.Errorf("errors.As(CodeError bọc) = false hoặc Code = %d, muốn 422", ce.Code)
	}
	var pce *CodeError
	if !errors.As(fmt.Errorf("w: %w", ptrErr), &pce) || pce.Code != 422 {
		t.Error("errors.As với đích *CodeError phải khớp khi bọc con trỏ")
	}
}
