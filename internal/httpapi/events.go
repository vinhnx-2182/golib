package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/vinhnx-2182/golib/internal/catalog"
)

// event là phong bì sự kiện: Type quyết định cách đọc Data, nên Data giữ nguyên dạng JSON thô tới khi biết Type.
type event struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
}

// postEvent nhận một sự kiện và trả mô tả của nó. Chưa đổi dữ liệu nào trong kho.
func (a *API) postEvent(w http.ResponseWriter, r *http.Request) {
	var ev event
	if err := decodeJSON(w, r, &ev); err != nil {
		badJSON(w, err)
		return
	}
	result, err := describeEvent(ev)
	if err != nil {
		writeErrorJSON(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"result": result})
}

// describeEvent đọc Data theo Type. Lỗi trả về dành cho client.
func describeEvent(ev event) (string, error) {
	switch ev.Type {
	case "book.created":
		var d struct {
			Title string `json:"title"`
		}
		if err := decodeData(ev, &d); err != nil {
			return "", err
		}
		if d.Title == "" {
			return "", errors.New("book.created: thiếu title")
		}
		return fmt.Sprintf("tạo sách %q", d.Title), nil
	case "loan.returned":
		var d struct {
			LoanID     int  `json:"loan_id"`
			ReturnedAt Date `json:"returned_at"` // không bắt buộc
		}
		if err := decodeData(ev, &d); err != nil {
			return "", err
		}
		if d.LoanID < 1 {
			return "", errors.New("loan.returned: loan_id phải là số nguyên dương")
		}
		if d.ReturnedAt.IsZero() {
			return fmt.Sprintf("trả phiếu %d", d.LoanID), nil
		}
		return fmt.Sprintf("trả phiếu %d ngày %s", d.LoanID, d.ReturnedAt.Format("02/01/2006")), nil
	default:
		return "", fmt.Errorf("loại event lạ: %q", ev.Type)
	}
}

// decodeData đọc ev.Data vào dst. Khoá lạ được bỏ qua để bên gửi thêm trường mà không làm hỏng bên nhận.
func decodeData(ev event, dst any) error {
	if ev.Data == nil {
		return fmt.Errorf("%s: thiếu data", ev.Type)
	}
	err := json.Unmarshal(ev.Data, dst)
	if e, ok := errors.AsType[*catalog.ValidationError](err); ok {
		return fmt.Errorf("%s: %w", ev.Type, e)
	}
	if err != nil { // cú pháp đã được kiểm tra khi đọc phong bì, chỉ còn sai kiểu
		return fmt.Errorf("%s: data sai kiểu dữ liệu", ev.Type)
	}
	return nil
}
