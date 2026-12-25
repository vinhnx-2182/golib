package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strconv"

	"github.com/vinhnx-2182/golib/internal/catalog"
)

// bookJSON là phần của catalog.Book mà API trả ra.
type bookJSON struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Author    string `json:"author"`
	Available int    `json:"available"`
}

func toBookJSON(b catalog.Book) bookJSON {
	return bookJSON{ID: b.ID, Title: b.Title, Author: b.Author, Available: b.Available}
}

func (a *API) listBooks(w http.ResponseWriter, r *http.Request) {
	// Map trả slice khác nil nên kho rỗng cho [] chứ không phải null.
	writeJSON(w, http.StatusOK, catalog.Map(a.Store.List(), toBookJSON))
}

// pathID đọc {id} trên đường dẫn; không phải số nguyên dương thì trả 400 cho client và ok == false.
func pathID(w http.ResponseWriter, r *http.Request) (id int, ok bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		writeErrorJSON(w, http.StatusBadRequest, "id must be a positive integer")
		return 0, false
	}
	return id, true
}

func (a *API) getBook(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	b, ok := a.Store.Get(id)
	if !ok {
		a.writeError(w, catalog.ErrNotFound)
		return
	}
	writeJSON(w, http.StatusOK, toBookJSON(b))
}

// createBook tạo sách từ body JSON. Mới chỉ kiểm tra JSON đọc được và ISBN không trùng.
func (a *API) createBook(w http.ResponseWriter, r *http.Request) {
	var b catalog.Book
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
		writeErrorJSON(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	b, err := a.addBook(b)
	if err != nil {
		a.writeError(w, err)
		return
	}
	w.Header().Set("Location", fmt.Sprintf("/books/%d", b.ID))
	writeJSON(w, http.StatusCreated, toBookJSON(b))
}

// addBook lưu sách mới, trả ErrDuplicate khi ISBN đã có. ID do Store cấp và mọi bản đều còn trên kệ,
// bất kể client gửi gì.
func (a *API) addBook(b catalog.Book) (catalog.Book, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if slices.ContainsFunc(a.Store.List(), func(x catalog.Book) bool { return x.ISBN == b.ISBN }) {
		return catalog.Book{}, catalog.ErrDuplicate
	}
	b.Available = b.Copies
	return a.Store.Add(b), nil
}
