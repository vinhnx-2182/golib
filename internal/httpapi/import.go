package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/vinhnx-2182/golib/internal/catalog"
)

// maxImport là kích thước tối đa của body POST /books/import.
const maxImport = 50 << 20 // 50 MiB

// importTimeout thay WriteTimeout của server cho POST /books/import: INSERT từng sách nên file lớn có thể
// lâu hơn 10 giây, khi đó sách đã lưu mà client không nhận được trả lời.
const importTimeout = 2 * time.Minute

// errNotArray báo body nhập sách không phải mảng JSON.
var errNotArray = errors.New("body phải là một mảng JSON")

// itemError là lỗi của phần tử thứ Index (đếm từ 0) khi đọc mảng sách.
type itemError struct {
	Index int
	Err   error
}

func (e *itemError) Error() string { return fmt.Sprintf("phần tử %d: %v", e.Index, e.Err) }
func (e *itemError) Unwrap() error { return e.Err }

// importBooks đọc mảng JSON từ r, gọi add cho từng sách và trả số sách đã đọc. Mỗi lúc chỉ một phần tử
// nằm trong bộ nhớ, không phải cả mảng. Dừng ở lỗi đầu tiên; lỗi của một phần tử là *itemError.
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
			return n, &itemError{Index: n, Err: err}
		}
		if fields := req.validate(); len(fields) > 0 {
			return n, &itemError{Index: n, Err: fieldsError(fields)}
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
	// Lỗi chỉ xảy ra khi w không hỗ trợ đặt hạn (httptest), khi đó giữ hạn cũ.
	_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(importTimeout))
	var books []catalog.Book
	n, err := importBooks(http.MaxBytesReader(w, r.Body, maxImport), func(b catalog.Book) { books = append(books, b) })
	if err != nil {
		writeImportError(w, err)
		return
	}
	if err := a.Store.ImportBooks(r.Context(), books); errors.Is(err, catalog.ErrDuplicate) {
		writeErrorJSON(w, http.StatusBadRequest, err.Error())
		return
	} else if err != nil {
		a.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"imported": n})
}

// writeImportError trả lỗi nhập sách: lỗi của phần tử là 400 kèm chỉ số, còn lại như badJSON.
func writeImportError(w http.ResponseWriter, err error) {
	e, ok := errors.AsType[*itemError](err)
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
