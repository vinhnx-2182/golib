// Package store chứa các kho lưu trữ dữ liệu của GoLib.
package store

// Repo là kho key-value trong bộ nhớ, dùng chung cho mọi loại dữ liệu:
// K là kiểu khoá (phải so sánh được bằng ==, vì map yêu cầu vậy), V là kiểu giá trị.
// Repo không an toàn khi dùng đồng thời từ nhiều goroutine.
type Repo[K comparable, V any] struct {
	items map[K]V
}

// NewRepo tạo kho rỗng. Phải gọi hàm này (không dùng Repo{}) vì map nil không ghi được.
func NewRepo[K comparable, V any]() *Repo[K, V] {
	return &Repo[K, V]{items: make(map[K]V)}
}

// Put lưu v dưới khoá k; khoá đã có thì ghi đè.
func (r *Repo[K, V]) Put(k K, v V) {
	r.items[k] = v
}

// Get trả giá trị của khoá k. Khoá không tồn tại thì trả (zero value của V, false).
func (r *Repo[K, V]) Get(k K) (V, bool) {
	v, ok := r.items[k]
	return v, ok
}

// Delete xoá khoá k; khoá không tồn tại thì không làm gì.
func (r *Repo[K, V]) Delete(k K) {
	delete(r.items, k)
}

// Len trả số phần tử đang lưu.
func (r *Repo[K, V]) Len() int {
	return len(r.items)
}
