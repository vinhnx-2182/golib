package catalog

import "testing"

func TestBorrow(t *testing.T) {
	avail := 1
	if !Borrow(&avail) || avail != 0 {
		t.Fatalf("lần 1: Borrow phải thành công và còn 0, got avail = %d", avail)
	}
	if Borrow(&avail) || avail != 0 {
		t.Fatalf("lần 2: Borrow phải thất bại và vẫn còn 0, got avail = %d", avail)
	}
}

func TestReturn(t *testing.T) {
	avail := 0
	Return(&avail, 2)
	Return(&avail, 2)
	Return(&avail, 2)
	if avail != 2 {
		t.Errorf("Return không được vượt tổng số bản: avail = %d, want 2", avail)
	}
}

func TestBorrowByValue(t *testing.T) {
	avail := 1
	if !BorrowByValue(avail) {
		t.Error("BorrowByValue(1) = false, want true")
	}
	if avail != 1 {
		t.Errorf("truyền tham trị phải giữ nguyên biến gốc: avail = %d, want 1", avail)
	}
}

func TestNewIDGen(t *testing.T) {
	a, b := NewIDGen(1), NewIDGen(100)
	got := []int{a(), a(), b(), a(), b()}
	want := []int{1, 2, 100, 3, 101}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("lần gọi %d: got %d, want %d (toàn bộ: %v)", i, got[i], want[i], got)
		}
	}
}
