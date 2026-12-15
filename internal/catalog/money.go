package catalog

// VND là số tiền đồng. Kiểu riêng (nền int) để không cộng nhầm với số ngày, số bản...
type VND int

// Number là ràng buộc cho mọi kiểu có nền là số nguyên hoặc số thực.
// Dấu ~ nghĩa là "kiểu nào có underlying type này", nên VND (nền int) thoả ~int.
// Không có ~, chỉ đúng kiểu int mới thoả, VND bị loại.
type Number interface {
	~int | ~int64 | ~float64
}

// Sum cộng các giá trị; không có giá trị nào thì trả 0.
func Sum[T Number](xs ...T) T {
	var total T
	for _, x := range xs {
		total += x
	}
	return total
}
