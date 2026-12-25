package httpapi

import (
	json "encoding/json/v2"
	"net/http"
)

// decodeJSONv2 là bản dùng encoding/json/v2 của decodeJSON, cùng bảng mã lỗi khi đi qua badJSON.
// UnmarshalRead đọc tới hết body nên tự từ chối dữ liệu thừa phía sau. Khác v1: tên khoá phân biệt
// hoa thường và khoá trùng là lỗi cú pháp.
func decodeJSONv2(w http.ResponseWriter, r *http.Request, dst any) error {
	if err := checkContentType(r); err != nil {
		return err
	}
	return json.UnmarshalRead(http.MaxBytesReader(w, r.Body, maxBody), dst, json.RejectUnknownMembers(true))
}
