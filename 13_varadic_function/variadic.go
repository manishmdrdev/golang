package main

import "fmt"

func sum(nums ...int) int {
	total := 0

	for _, num := range nums {
		total = total + num
	}
	return total
}

func main() {
	// fmt.Println(1, 2, 3, 4, 5, "Hello")

	nums := []int{3, 4, 5, 6, 7}

	result := sum(nums...)
	fmt.Println(result)
}
