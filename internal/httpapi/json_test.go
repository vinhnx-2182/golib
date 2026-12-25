package httpapi

import (
	"cmp"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/vinhnx-2182/golib/internal/catalog"
)

func TestBookJSON(t *testing.T) {
	borrowed := time.Date(2026, 10, 8, 9, 0, 0, 0, catalog.VN)
	returned := borrowed.AddDate(0, 0, 3)
	loan := catalog.Loan{ID: 7, BookID: 1, MemberID: 2, BorrowedAt: borrowed, DueAt: catalog.DueDate(borrowed)}
	returnedLoan := loan
	returnedLoan.MarkReturned(returned)
	cases := []struct {
		name string
		in   any
		want string
	}{
		{"sách đủ trường",
			catalog.Book{ID: 1, ISBN: "9780134190440", Title: "The Go Programming Language", Author: "Donovan, Kernighan",
				Year: 2015, Genre: catalog.Tech, Copies: 2, Available: 1},
			`{"id":1,"isbn":"9780134190440","title":"The Go Programming Language","author":"Donovan, Kernighan","year":2015,"genre":"tech","copies":2,"available":1}`},
		{"sách thiếu author và year",
			catalog.Book{ID: 2, ISBN: "9786041000002", Title: "Ca dao", Copies: 1},
			`{"id":2,"isbn":"9786041000002","title":"Ca dao","genre":"fiction","copies":1,"available":0}`},
		{"phiếu chưa trả", toLoanJSON(loan),
			`{"id":7,"book_id":1,"member_id":2,"borrowed_at":"2026-10-08T09:00:00+07:00","due_at":"2026-10-22"}`},
		{"phiếu đã trả", toLoanJSON(returnedLoan),
			`{"id":7,"book_id":1,"member_id":2,"borrowed_at":"2026-10-08T09:00:00+07:00","due_at":"2026-10-22","returned_at":"2026-10-11T09:00:00+07:00"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := json.Marshal(c.in)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != c.want {
				t.Errorf("JSON = %s\nmuốn   %s", got, c.want)
			}
		})
	}
}

func TestDateUnmarshal(t *testing.T) {
	cases := []struct {
		name, in, want string // want là ngày đọc được
		errPart        string // khác rỗng: phải lỗi và chứa chuỗi này
	}{
		{"đúng định dạng", `{"due_at":"2026-10-22"}`, "2026-10-22", ""},
		{"null giữ nguyên", `{"due_at":null}`, "0001-01-01", ""},
		{"dd/mm/yyyy", `{"due_at":"22/10/2026"}`, "", "YYYY-MM-DD"},
		{"tháng 13", `{"due_at":"2026-13-01"}`, "", "YYYY-MM-DD"},
		{"số", `{"due_at":20261022}`, "", "YYYY-MM-DD"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var l LoanJSON
			err := json.Unmarshal([]byte(c.in), &l)
			if c.errPart != "" {
				if err == nil || !strings.Contains(err.Error(), c.errPart) {
					t.Errorf("lỗi = %v, muốn chứa %s", err, c.errPart)
				}
				return
			}
			if got := l.DueAt.Format(time.DateOnly); err != nil || got != c.want {
				t.Errorf("DueAt = %s, %v; muốn %s", got, err, c.want)
			}
		})
	}
}

// TestCreateBookJSON chạy cùng bảng với decodeJSON (v1) và decodeJSONv2: mã giống hệt nhau,
// vài thông điệp khác nhau ghi ở wantV2.
func TestCreateBookJSON(t *testing.T) {
	const valid = `{"isbn":"9780134190440","title":"Go","copies":1}`
	big := `{"title":"` + strings.Repeat("a", 2<<20) + `"}`
	cases := []struct {
		name, contentType, body string
		status                  int
		want, wantV2            string // wantV2 rỗng thì như want
	}{
		{"hợp lệ", "application/json", valid, 201,
			`{"id":4,"isbn":"9780134190440","title":"Go","genre":"fiction","copies":1,"available":1}`, ""},
		{"có charset", "application/json; charset=utf-8", valid, 201, `"id":4`, ""},
		{"thiếu Content-Type", "", valid, 415, "application/json", ""},
		{"sai Content-Type", "application/x-www-form-urlencoded", valid, 415, "application/json", ""},
		{"sai cú pháp", "application/json", `{"isbn":"1",}`, 400, `{"error":"JSON sai cú pháp ở byte 13"}`, "byte 12"},
		{"khoá lạ", "application/json", `{"isbn":"9780134190440","title":"Go","copies":1,"id":5}`, 400, `unknown field \"id\"`, ""},
		{"sai kiểu", "application/json", `{"copies":"một"}`, 400, `trường \"copies\"`, ""},
		{"không phải object", "application/json", `[]`, 400, "object", ""},
		{"body rỗng", "application/json", "", 400, "body rỗng", "bị cắt"},
		{"bị cắt", "application/json", `{"isbn":`, 400, "bị cắt", ""},
		{"hai giá trị", "application/json", valid + valid, 400, "một giá trị", "byte 49"},
		{"vi phạm quy tắc", "application/json", `{"isbn":"123","title":" ","copies":0}`, 422,
			`"fields":{"copies":"phải từ 1 trở lên","isbn":"phải gồm đúng 13 chữ số","title":"không được rỗng"}`, ""},
		{"thể loại lạ", "application/json", `{"genre":"novel"}`, 422, "fiction|science|history|tech", ""},
		{"body 2 MiB", "application/json", big, 413, "1048576", ""},
		{"quá lớn sau giá trị đầu", "application/json", valid + strings.Repeat(" ", 2<<20), 413, "1048576", ""},
	}
	decoders := []struct {
		name   string
		decode func(http.ResponseWriter, *http.Request, any) error
	}{{"v1", decodeJSON}, {"v2", decodeJSONv2}}
	for _, d := range decoders {
		for _, c := range cases {
			t.Run(d.name+"/"+c.name, func(t *testing.T) {
				a, _ := newTestAPI(t)
				a.decode = d.decode
				req := httptest.NewRequest(http.MethodPost, "/books", strings.NewReader(c.body))
				req.Header.Set("X-API-Key", "k-alice")
				if c.contentType != "" {
					req.Header.Set("Content-Type", c.contentType)
				}
				want := c.want
				if d.name == "v2" {
					want = cmp.Or(c.wantV2, want)
				}
				rec := httptest.NewRecorder()
				a.Routes().ServeHTTP(rec, req)
				if rec.Code != c.status {
					t.Errorf("status = %d, muốn %d", rec.Code, c.status)
				}
				if !strings.Contains(rec.Body.String(), want) {
					t.Errorf("body = %s, muốn chứa %s", rec.Body, want)
				}
			})
		}
	}
}

// Khoá trùng: v1 lấy giá trị cuối, v2 từ chối.
func TestDecodeDuplicateKey(t *testing.T) {
	const body = `{"isbn":"9780134190440","title":"A","title":"B","copies":1}`
	a, _ := newTestAPI(t)
	if rec := do(a.Routes(), "POST", "/books", "k-alice", body); rec.Code != 201 || !strings.Contains(rec.Body.String(), `"title":"B"`) {
		t.Errorf("v1 trả %d %s, muốn 201 với title B", rec.Code, rec.Body)
	}
	a, _ = newTestAPI(t)
	a.decode = decodeJSONv2
	if rec := do(a.Routes(), "POST", "/books", "k-alice", body); rec.Code != 400 || !strings.Contains(rec.Body.String(), `khoá \"title\" bị trùng`) {
		t.Errorf("v2 trả %d %s, muốn 400 khoá trùng", rec.Code, rec.Body)
	}
}

func TestLoanDueAt(t *testing.T) {
	a, _ := newTestAPI(t)
	a.now = func() time.Time { return time.Date(2026, 10, 8, 9, 0, 0, 0, catalog.VN) }
	rec := do(a.Routes(), "POST", "/loans", "k-alice", `{"book_id":1}`)
	want := `{"id":1,"book_id":1,"member_id":1,"borrowed_at":"2026-10-08T09:00:00+07:00","due_at":"2026-10-22"}`
	if got := strings.TrimSpace(rec.Body.String()); rec.Code != http.StatusCreated || got != want {
		t.Errorf("trả %d %s\nmuốn 201 %s", rec.Code, got, want)
	}
}

func TestEvents(t *testing.T) {
	cases := []struct {
		name, body string
		status     int
		want       string
	}{
		{"trả phiếu", `{"type":"loan.returned","data":{"loan_id":42}}`, 200, `{"result":"trả phiếu 42"}`},
		{"trả phiếu có ngày", `{"type":"loan.returned","data":{"loan_id":42,"returned_at":"2026-10-20"}}`, 200,
			`{"result":"trả phiếu 42 ngày 20/10/2026"}`},
		{"tạo sách", `{"type":"book.created","data":{"title":"Go"}}`, 200, `{"result":"tạo sách \"Go\""}`},
		{"loại lạ", `{"type":"x","data":{}}`, 422, `{"error":"loại event lạ: \"x\""}`},
		{"sai ngày", `{"type":"loan.returned","data":{"loan_id":42,"returned_at":"20/10/2026"}}`, 422, "YYYY-MM-DD"},
		{"thiếu loan_id", `{"type":"loan.returned","data":{}}`, 422, "loan_id"},
		{"thiếu title", `{"type":"book.created","data":{}}`, 422, "title"},
		{"thiếu data", `{"type":"loan.returned"}`, 422, "thiếu data"},
		{"data sai kiểu", `{"type":"loan.returned","data":[]}`, 422, "sai kiểu"},
		{"phong bì có khoá lạ", `{"type":"loan.returned","data":{"loan_id":1},"x":1}`, 400, "unknown field"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a, _ := newTestAPI(t)
			rec := do(a.Routes(), "POST", "/events", "", c.body)
			if rec.Code != c.status || !strings.Contains(rec.Body.String(), c.want) {
				t.Errorf("trả %d %s, muốn %d chứa %s", rec.Code, rec.Body, c.status, c.want)
			}
		})
	}
}
