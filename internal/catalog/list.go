package catalog

// List là slice có thêm method. Kiểu nền là []E nên vẫn range, len, index như slice thường.
type List[E any] []E

// Filter giữ các phần tử thoả keep. Method thường: kiểu kết quả List[E] không đổi.
func (l List[E]) Filter(keep func(E) bool) List[E] {
	var out List[E]
	for _, v := range l {
		if keep(v) {
			out = append(out, v)
		}
	}
	return out
}

// Map là generic method (Go 1.27): ngoài tham số kiểu E của List còn có tham số kiểu F riêng
// của method, nên đổi được List[E] thành List[F] ngay trên giá trị, không cần hàm tự do như catalog.Map.
// Gọi được cả dạng suy luận l.Map(f) lẫn tường minh l.Map[string](f).
func (l List[E]) Map[F any](f func(E) F) List[F] {
	out := make(List[F], 0, len(l))
	for _, v := range l {
		out = append(out, f(v))
	}
	return out
}
