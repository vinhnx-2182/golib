// Command golib là CLI quản lý thư viện sách GoLib.
package main

import (
	crand "crypto/rand"
	"fmt"
	"math/rand/v2"

	"github.com/vinhnx-2182/golib/internal/catalog"
)

var version = loadVersion()

func loadVersion() string {
	fmt.Println("main: khởi tạo biến version")
	return "0.2"
}

func init() {
	fmt.Println("main: init")
}

func main() {
	catalog.Add("  Lập trình   Go ")
	catalog.Add("Clean Code")

	fmt.Println(banner(version))
	fmt.Printf("Số đầu sách: %d · tối đa mượn: %d\n", catalog.Count(), catalog.MaxLoans)
	fmt.Println("Số ngẫu nhiên:", rand.IntN(100))
	fmt.Println("Độ dài crand.Text():", len(crand.Text()))
}
