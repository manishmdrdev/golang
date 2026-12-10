package main

import "fmt"

// ---------------------------------------------------------------
// 1. Generic function
// ---------------------------------------------------------------
// [T any] declares a "type parameter" named T.
// `any` is a constraint meaning "T can be any type".
// Before generics you needed one function per type, e.g.:
//
//	func printSlice(items []int) { ... }
//
// Now one function works for []int, []string, []float64, etc.
func printSlice[T any](items []T) {
	for _, item := range items {
		fmt.Println(item)
	}
}

// ---------------------------------------------------------------
// 2. Generic function with the `comparable` constraint
// ---------------------------------------------------------------
// `comparable` is only needed when you use == or !=.
// This is the right place to use it (it was not needed in printSlice).
func contains[T comparable](items []T, target T) bool {
	for _, item := range items {
		if item == target { // == requires T to be comparable
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------
// 3. Generic type (struct)
// ---------------------------------------------------------------
// Stack[T] can hold elements of any one type, chosen when you create it.
// Your original `[]struct{ elements []int }` was a slice of structs and
// only worked with int. A stack is just ONE struct holding ONE slice.
type Stack[T any] struct {
	elements []T
}

// Methods on a generic type repeat the type parameter in the receiver: Stack[T].
// Use a pointer receiver (*Stack[T]) because we modify the stack.
func (s *Stack[T]) Push(item T) {
	s.elements = append(s.elements, item)
}

// Pop removes and returns the top element.
// If the stack is empty we return the "zero value" of T plus false.
// `var zero T` gives the zero value (0 for int, "" for string, nil for pointers...).
func (s *Stack[T]) Pop() (T, bool) {
	var zero T
	if len(s.elements) == 0 {
		return zero, false
	}
	last := len(s.elements) - 1
	item := s.elements[last]
	s.elements = s.elements[:last] // shrink the slice by one
	return item, true
}

func main() {
	nums := []int{1, 2, 3, 4}
	lang := []string{"golang", "javascript", "typescript"}

	// Go infers T from the argument, so no need to write printSlice[int](nums).
	printSlice(nums) // T = int
	printSlice(lang) // T = string

	fmt.Println(contains(nums, 3))        // true
	fmt.Println(contains(lang, "python")) // false

	// For generic TYPES you must state T explicitly (no inference here).
	intStack := &Stack[int]{}
	intStack.Push(10)
	intStack.Push(20)

	if v, ok := intStack.Pop(); ok {
		fmt.Println("popped:", v) // popped: 20
	}

	strStack := &Stack[string]{}
	strStack.Push("go")
	if v, ok := strStack.Pop(); ok {
		fmt.Println("popped:", v) // popped: go
	}
}
