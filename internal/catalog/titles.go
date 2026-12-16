package catalog

// TitlesGrow trả tên các sách, để append tự mở rộng slice từ nil.
// Mỗi lần hết cap, append cấp phát mảng mới (khoảng gấp đôi) rồi chép phần tử cũ sang,
// nên với n sách có khoảng log2(n) lần cấp phát và chép lại dữ liệu nhiều lần.
func TitlesGrow(books []Book) []string {
	var out []string
	for _, b := range books {
		out = append(out, b.Title)
	}
	return out
}

// TitlesPrealloc trả tên các sách, biết trước đúng len(books) phần tử nên cấp phát
// một mảng đủ lớn ngay từ đầu: chỉ 1 lần cấp phát, append không bao giờ phải mở rộng.
func TitlesPrealloc(books []Book) []string {
	out := make([]string, 0, len(books))
	for _, b := range books {
		out = append(out, b.Title)
	}
	return out
}

// IndexByISBN dựng chỉ mục ISBN -> vị trí trong books.
// Gợi ý dung lượng len(books) cho make để map không phải tăng trưởng và băm lại khi nạp dần.
func IndexByISBN(books []Book) map[string]int {
	idx := make(map[string]int, len(books))
	for i, b := range books {
		idx[b.ISBN] = i
	}
	return idx
}
