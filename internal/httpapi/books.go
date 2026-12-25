package httpapi

import (
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/vinhnx-2182/golib/internal/catalog"
)

// createBookReq là body của POST /books. Tách khỏi catalog.Book để client không đặt được id và available.
type createBookReq struct {
	ISBN   string        `json:"isbn"`
	Title  string        `json:"title"`
	Author string        `json:"author"`
	Year   int           `json:"year"`
	Genre  catalog.Genre `json:"genre"` // không gửi thì là fiction
	Copies int           `json:"copies"`
}

var isbn13 = regexp.MustCompile(`^[0-9]{13}$`)

// validate trả lỗi theo tên trường JSON; map rỗng khi hợp lệ.
func (req createBookReq) validate() map[string]string {
	fields := make(map[string]string)
	if !isbn13.MatchString(req.ISBN) {
		fields["isbn"] = "phải gồm đúng 13 chữ số"
	}
	if strings.TrimSpace(req.Title) == "" {
		fields["title"] = "không được rỗng"
	}
	if req.Copies < 1 {
		fields["copies"] = "phải từ 1 trở lên"
	}
	return fields
}

func (a *API) listBooks(w http.ResponseWriter, r *http.Request) {
	// List trả slice khác nil nên kho rỗng cho [] chứ không phải null.
	writeJSON(w, http.StatusOK, a.Store.List())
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
	writeJSON(w, http.StatusOK, b)
}

// book đổi req thành sách mới: mọi bản đều còn trên kệ, ID do Store cấp.
func (req createBookReq) book() catalog.Book {
	return catalog.Book{
		ISBN: req.ISBN, Title: req.Title, Author: req.Author, Year: req.Year, Genre: req.Genre,
		Copies: req.Copies, Available: req.Copies,
	}
}

// createBook tạo sách từ body JSON.
func (a *API) createBook(w http.ResponseWriter, r *http.Request) {
	var req createBookReq
	if err := a.decode(w, r, &req); err != nil {
		badJSON(w, err)
		return
	}
	if fields := req.validate(); len(fields) > 0 {
		writeInvalid(w, fields)
		return
	}
	b, err := a.addBook(req.book())
	if err != nil {
		a.writeError(w, err)
		return
	}
	w.Header().Set("Location", fmt.Sprintf("/books/%d", b.ID))
	writeJSON(w, http.StatusCreated, b)
}

// addBook lưu sách mới, trả ErrDuplicate khi ISBN đã có. ID do Store cấp.
func (a *API) addBook(b catalog.Book) (catalog.Book, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if slices.ContainsFunc(a.Store.List(), func(x catalog.Book) bool { return x.ISBN == b.ISBN }) {
		return catalog.Book{}, catalog.ErrDuplicate
	}
	return a.Store.Add(b), nil
}
