package store

import (
	"context"
	"fmt"
	"time"

	"github.com/vinhnx-2182/golib/internal/catalog"
)

// BookReader là phần chỉ đọc của kho sách. Hàm nào chỉ cần đọc nên nhận BookReader:
// interface nhỏ giúp test bằng một fake vài dòng thay vì dựng cả kho thật.
type BookReader interface {
	// Get trả sách theo ID; ok == false khi không có.
	Get(id int) (b catalog.Book, ok bool)
	// List trả mọi sách, sắp xếp theo ID tăng dần.
	List() []catalog.Book
}

// BookWriter là phần ghi của kho sách.
type BookWriter interface {
	// Add lưu sách mới, gán ID tăng dần từ 1 và trả sách đã có ID.
	Add(b catalog.Book) catalog.Book
	// Update ghi đè sách có cùng ID; trả false (và không lưu gì) khi ID chưa có.
	Update(b catalog.Book) bool
}

// Store là kho dữ liệu của HTTP API: MemoryStore dùng cho test, PGStore dùng khi chạy thật.
// Khác BookReader/BookWriter của CLI, mọi method nhận ctx và trả error vì database có thể chậm hoặc hỏng.
type Store interface {
	// Ping trả lỗi khi kho không phản hồi.
	Ping(ctx context.Context) error
	// AddBook lưu sách mới và trả sách đã có ID; ErrDuplicate khi ISBN đã có.
	AddBook(ctx context.Context, b catalog.Book) (catalog.Book, error)
	// AddBooks lưu tất cả hoặc không lưu gì. ISBN trùng thì trả ErrDuplicate, thường bọc trong *ItemError.
	AddBooks(ctx context.Context, books []catalog.Book) error
	// GetBook trả ErrNotFound khi không có sách.
	GetBook(ctx context.Context, id int) (catalog.Book, error)
	// ListBooks trả mọi sách theo ID tăng dần; không có sách thì trả slice rỗng khác nil.
	ListBooks(ctx context.Context) ([]catalog.Book, error)
	// DeleteBook trả ErrNotFound khi không có sách, ErrHasLoans khi sách đã có phiếu mượn.
	DeleteBook(ctx context.Context, id int) error
	// Borrow tạo phiếu mượn lúc at và giảm số bản trên kệ. Bị từ chối thì không đổi gì và trả *catalog.LoanError
	// bọc ErrNotFound, ErrNoCopies hoặc ErrLimitReached.
	Borrow(ctx context.Context, bookID, memberID int, at time.Time) (catalog.Loan, error)
	Stats(ctx context.Context) (Stats, error)
}

// Stats là số liệu tổng của kho.
type Stats struct {
	Books     int `json:"books"`     // số đầu sách
	Available int `json:"available"` // tổng số bản còn trên kệ
	Loans     int `json:"loans"`     // số phiếu mượn, kể cả đã trả
}

// ItemError là lỗi của phần tử thứ Index (đếm từ 0) khi thêm hoặc đọc một danh sách.
type ItemError struct {
	Index int
	Err   error
}

func (e *ItemError) Error() string { return fmt.Sprintf("phần tử %d: %v", e.Index, e.Err) }
func (e *ItemError) Unwrap() error { return e.Err }

// firstDuplicate trả *ItemError cho sách đầu tiên có ISBN nằm trong seen hoặc lặp lại trong books.
// seen bị thêm các ISBN của books.
func firstDuplicate(books []catalog.Book, seen map[string]bool) error {
	for i, b := range books {
		if seen[b.ISBN] {
			return &ItemError{i, catalog.ErrDuplicate}
		}
		seen[b.ISBN] = true
	}
	return nil
}

// CountAvailable đếm số đầu sách còn bản trên kệ trong r (không phải tổng số bản).
func CountAvailable(r BookReader) int {
	n := 0
	for _, b := range r.List() {
		if b.IsAvailable() {
			n++
		}
	}
	return n
}

// Report tóm tắt kho, ví dụ "3 đầu sách, 2 còn trên kệ".
func Report(r BookReader) string {
	return fmt.Sprintf("%d đầu sách, %d còn trên kệ", len(r.List()), CountAvailable(r))
}
