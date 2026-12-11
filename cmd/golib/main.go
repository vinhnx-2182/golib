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

	fmt.Println(catalog.Fiction, catalog.Tech)
	fmt.Println(catalog.MaxLoans, catalog.LoanDays)

	fmt.Println(catalog.TotalFine())
	fmt.Println(catalog.TotalFine(5_000, 15_000))
	fmt.Println(catalog.FeeInfo(25))

	bookID, loanID := catalog.NewIDGen(1), catalog.NewIDGen(100)
	fmt.Println(bookID(), bookID(), bookID())
	fmt.Println(loanID(), bookID())

	avail := 1
	fmt.Println(catalog.Borrow(&avail), avail)
	fmt.Println(catalog.Borrow(&avail), avail)
	catalog.Return(&avail, 1)
	fmt.Println(avail)
}
