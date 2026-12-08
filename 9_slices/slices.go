package main

import "fmt"

// slice -> not need to initalize the length
// most used construct in go
// + useful method
func main() {
	// declaration of the slice
	// uninitialized slice is nil
	// var nums []int
	// fmt.Println(nums == nil) // ->return:true
	// fmt.Println(len(nums))	// ->return:0

	// var nums = make([]int, 2, 5)
	// capacity ->maximum numbers of elements can fit
	// fmt.Println(cap(nums)) // return:2

	// fmt.Println(nums == nil) //	return:fales

	// var nums = make([]int, 0, 5)
	// // add to element on the nums
	// nums = append(nums, 1)
	// nums = append(nums, 2)
	// nums = append(nums, 3)
	// nums = append(nums, 4)
	// nums = append(nums, 5)
	// nums = append(nums, 6)
	// nums = append(nums, 7)
	// nums = append(nums, 8)
	// nums = append(nums, 9)
	// nums = append(nums, 10)
	// fmt.Println(nums)
	// fmt.Println(cap(nums))

	// var nums = make([]int, 0, 5)
	// nums = append(nums, 2)

	// var nums2 = make([]int, len(nums))
	// // copy function
	// copy(nums2, nums)

	// fmt.Println(nums, nums2)

	// slice package
	// var nums = []int{1, 2, 3}
	// var nums2 = []int{1, 2, 4}

	// fmt.Println(slices.Equal(nums, nums2))

	var nums = [][]int{{1, 2, 3}, {4, 5, 6}}
	fmt.Println(nums)
}
