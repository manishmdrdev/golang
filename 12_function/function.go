package main

import "fmt"

// func add(a int, b int) int {
// 	return a + b
// }

func getLanguages() (string, string, string) {
	return "golang", "javascript", "c"
}

func main() {
	// result := add(3, 5)
	// fmt.Println(result)

	fmt.Println(getLanguages())
}
