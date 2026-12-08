package main

import "fmt"

// for -> Only construct in go for looping
func main() {
	// while loop
	// i := 1
	// for i <= 3 {
	// 	fmt.Println(i)
	// 	i = i + 1
	// }

	// classic for loop
	// for i := 0; i <= 3; i++ {
	// 	// break
	// 	if i == 2 {
	// 		continue
	// 	}
	// 	fmt.Println(i)
	// }

	// the following for loop is exclude the Number 3 so
	// It print only 0, 1, 2
	for i := range 3 {
		fmt.Println(i)
	}
}
