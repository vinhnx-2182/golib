// Command golib là CLI quản lý thư viện sách GoLib.  <-- (1) Doc Comment
package main // (2) Khai báo package

import "fmt" // (3) Import thư viện dùng tới

var version = "0.1" // (4) Khai báo cấp package (biến, hằng, kiểu, hàm)

func main() {
	fmt.Println("GoLib v" + version) // (5) Câu lệnh & (6) Biểu thức
}
