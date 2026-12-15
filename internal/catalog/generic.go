package catalog

import "cmp"

// Filter trả về slice mới gồm các phần tử của s thoả keep, giữ nguyên thứ tự.
// Không có phần tử nào thoả thì trả slice nil.
func Filter[T any](s []T, keep func(T) bool) []T {
	var out []T
	for _, v := range s {
		if keep(v) {
			out = append(out, v)
		}
	}
	return out
}

// Map áp dụng f lên từng phần tử của s và trả slice kết quả cùng độ dài, cùng thứ tự.
// Kiểu đầu ra U có thể khác kiểu đầu vào T (ví dụ Book -> string).
func Map[T, U any](s []T, f func(T) U) []U {
	out := make([]U, 0, len(s))
	for _, v := range s {
		out = append(out, f(v))
	}
	return out
}

// MaxOf trả phần tử lớn nhất của s. Slice rỗng thì trả (zero, false) để người gọi
// phân biệt được "không có gì" với "giá trị lớn nhất là zero".
// cmp.Ordered cho phép dùng toán tử > trên mọi số nguyên, số thực và string.
func MaxOf[T cmp.Ordered](s []T) (T, bool) {
	var zero T
	if len(s) == 0 {
		return zero, false
	}
	m := s[0]
	for _, v := range s[1:] {
		if v > m {
			m = v
		}
	}
	return m, true
}
