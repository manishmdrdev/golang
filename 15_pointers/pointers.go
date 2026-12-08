package main

import "fmt"

// --------------------------------
// by Value
// --------------------------------
// changeNum receives a copy of num(pass by value), so change do not affect the caller
// func changeNum(num int) {
// 	num = 5
// 	fmt.Println("In change Number", num) // 5
// }

// --------------------------------
// by reference
// --------------------------------
func changeNum(num *int) {
	*num = 5
	fmt.Println("In change Number", *num) // 5
}
func main() {
	// --------------------------------
	// by Value
	// --------------------------------
	// num := 1
	// changeNum(num)

	// // num is main remains 1
	// fmt.Println("After change number in main function", num) // 1

	// --------------------------------
	// by reference
	// --------------------------------
	num := 1
	changeNum(&num)
	fmt.Println("After change number in main function", num) //5
}
