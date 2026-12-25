package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"strings"
	"time"

	"github.com/vinhnx-2182/golib/internal/catalog"
)

// maxBody là kích thước tối đa của body JSON.
const maxBody = 1 << 20 // 1 MiB

var (
	errNotJSON   = errors.New("Content-Type phải là application/json")
	errExtraData = errors.New("body chỉ được chứa một giá trị JSON")
)

// decodeJSON đọc đúng một giá trị JSON từ body vào dst; từ chối khoá lạ và body quá maxBody.
// Khi lỗi, đưa lỗi cho badJSON để trả client.
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	// Bỏ qua tham số như "; charset=utf-8".
	if mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mt != "application/json" {
		return errNotJSON
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	// Decode dừng ở cuối giá trị đầu tiên, nên phải tự kiểm tra phía sau không còn gì.
	if _, err := dec.Token(); err != io.EOF {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			return err
		}
		return errExtraData
	}
	return nil
}

// badJSON ánh xạ lỗi của decodeJSON sang mã HTTP: 415 sai Content-Type, 413 body quá lớn,
// 422 JSON đúng cú pháp nhưng giá trị không hợp lệ (thể loại, ngày), còn lại 400.
func badJSON(w http.ResponseWriter, err error) {
	status, msg := http.StatusBadRequest, "không đọc được JSON"
	if errors.Is(err, errNotJSON) {
		status, msg = http.StatusUnsupportedMediaType, err.Error()
	} else if e, ok := errors.AsType[*http.MaxBytesError](err); ok {
		status, msg = http.StatusRequestEntityTooLarge, fmt.Sprintf("body vượt quá %d byte", e.Limit)
	} else if e, ok := errors.AsType[*catalog.ValidationError](err); ok {
		status, msg = http.StatusUnprocessableEntity, e.Error()
	} else if e, ok := errors.AsType[*json.SyntaxError](err); ok {
		msg = fmt.Sprintf("JSON sai cú pháp ở byte %d", e.Offset)
	} else if e, ok := errors.AsType[*json.UnmarshalTypeError](err); ok {
		msg = fmt.Sprintf("trường %q không nhận kiểu %s", e.Field, e.Value)
		if e.Field == "" {
			msg = "body phải là một object JSON"
		}
	} else if errors.Is(err, io.EOF) {
		msg = "body rỗng"
	} else if errors.Is(err, io.ErrUnexpectedEOF) {
		msg = "JSON bị cắt giữa chừng"
	} else if errors.Is(err, errExtraData) {
		msg = err.Error()
	} else if field, ok := strings.CutPrefix(err.Error(), "json: unknown field "); ok {
		msg = "unknown field " + field // encoding/json không có kiểu lỗi riêng cho khoá lạ
	}
	writeErrorJSON(w, status, msg)
}

// writeErrorJSON trả {"error": msg} với mã status.
func writeErrorJSON(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// writeInvalid trả 422 kèm lỗi của từng trường.
func writeInvalid(w http.ResponseWriter, fields map[string]string) {
	writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"error": "dữ liệu không hợp lệ", "fields": fields})
}

// writeJSON trả v dạng JSON với mã status. Encode trước khi ghi header để khi lỗi còn đổi được sang 500.
func writeJSON(w http.ResponseWriter, status int, v any) {
	body, err := json.Marshal(v)
	if err != nil {
		slog.Error("encode JSON", "err", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(append(body, '\n')) // lỗi ghi nghĩa là client đã ngắt, không còn ai để báo
}

// Date là ngày lịch Việt Nam, ra JSON dạng "2026-10-22" (không có giờ).
type Date struct{ time.Time }

func (d Date) MarshalJSON() ([]byte, error) {
	return json.Marshal(d.Format(time.DateOnly))
}

// UnmarshalJSON nhận chuỗi YYYY-MM-DD; sai định dạng thì trả *catalog.ValidationError. null giữ nguyên giá trị cũ.
func (d *Date) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}
	bad := &catalog.ValidationError{Field: "date", Msg: fmt.Sprintf("%s phải có dạng YYYY-MM-DD", data)}
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return bad
	}
	t, err := time.ParseInLocation(time.DateOnly, s, catalog.VN)
	if err != nil {
		return bad
	}
	d.Time = t
	return nil
}
