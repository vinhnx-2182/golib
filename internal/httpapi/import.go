package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/vinhnx-2182/golib/internal/catalog"
)

// maxImport là kích thước tối đa của body POST /books/import.
const maxImport = 50 << 20 // 50 MiB

// errNotArray báo body nhập sách không phải mảng JSON.
var errNotArray = errors.New("body phải là một mảng JSON")

// elementError là lỗi của phần tử thứ Index (đếm từ 0) trong mảng nhập.
type elementError struct {
	Index int
	Err   error
}

func (e *elementError) Error() string { return fmt.Sprintf("phần tử %d: %v", e.Index, e.Err) }
func (e *elementError) Unwrap() error { return e.Err }

// importBooks đọc mảng JSON từ r, gọi add cho từng sách và trả số sách đã đọc. Mỗi lúc chỉ một phần tử
// nằm trong bộ nhớ, không phải cả mảng. Dừng ở lỗi đầu tiên; lỗi của một phần tử là *elementError.
func importBooks(r io.Reader, add func(catalog.Book)) (int, error) {
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	tok, err := dec.Token()
	if err != nil {
		return 0, err
	}
	if tok != json.Delim('[') {
		return 0, errNotArray
	}
	n := 0
	for dec.More() {
		var req createBookReq
		if err := dec.Decode(&req); err != nil {
			return n, &elementError{n, err}
		}
		if fields := req.validate(); len(fields) > 0 {
			return n, &elementError{n, fieldsError(fields)}
		}
		add(req.book())
		n++
	}
	if _, err := dec.Token(); err != nil { // dấu ] đóng mảng
		return n, err
	}
	return n, checkEnd(dec)
}

// postImport nhập một mảng sách: có một phần tử lỗi thì không nhập sách nào.
func (a *API) postImport(w http.ResponseWriter, r *http.Request) {
	if err := checkContentType(r); err != nil {
		badJSON(w, err)
		return
	}
	var books []catalog.Book
	n, err := importBooks(http.MaxBytesReader(w, r.Body, maxImport), func(b catalog.Book) { books = append(books, b) })
	if err == nil {
		err = a.addBooks(books)
	}
	if err != nil {
		writeImportError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"imported": n})
}

// writeImportError trả lỗi nhập sách: lỗi của phần tử là 400 kèm chỉ số, còn lại như badJSON.
func writeImportError(w http.ResponseWriter, err error) {
	e, ok := errors.AsType[*elementError](err)
	if !ok {
		badJSON(w, err)
		return
	}
	status, msg := jsonError(e.Err)
	if status != http.StatusRequestEntityTooLarge {
		status = http.StatusBadRequest
	}
	writeErrorJSON(w, status, fmt.Sprintf("phần tử %d: %s", e.Index, msg))
}

// addBooks lưu tất cả books, hoặc không lưu gì và trả *elementError khi có ISBN trùng.
// Gom ISBN vào map một lần, vì gọi addBook từng cuốn sẽ duyệt lại cả kho mỗi lần.
func (a *API) addBooks(books []catalog.Book) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	seen := make(map[string]bool)
	for _, b := range a.Store.List() {
		seen[b.ISBN] = true
	}
	for i, b := range books {
		if seen[b.ISBN] {
			return &elementError{i, catalog.ErrDuplicate}
		}
		seen[b.ISBN] = true
	}
	for _, b := range books {
		a.Store.Add(b)
	}
	return nil
}
