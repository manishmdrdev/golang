package main

import "fmt"

// number sequence of specific length
func main() {
	// zeroed values
	// int ->0, string->"", bool->false
	// var number [4]int

	// number[0] = 22
	// array length
	// fmt.Println(len(number))

	// fmt.Println(number[0])

	// fmt.Println(number)

	// var vals [4]bool
	// vals[2] = true
	// fmt.Println(vals)

	// nums := [3]int{1, 2, 3}
	// fmt.Println(nums)

	// 2d arrays
	nums := [2][2]int{{2, 3}, {5, 7}}
	fmt.Println(nums)

	// advantage or features or the Array
	// - fixed size, that is predictable
	// - Memory optimazation
	// - Contant time access
}
