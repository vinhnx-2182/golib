// Command typesdemo minh hoạ phép chia số nguyên, độ dài chuỗi và tràn số.
package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	fmt.Println(7/2, 7%2, 7.0/2)
	fmt.Println(len("Dế Mèn"), utf8.RuneCountInString("Dế Mèn"))

	var n int8 = 127
	n++
	fmt.Println(n)
}
