package main

import "fmt"

// counter returns a closure that maintains its own private count state
func counter() func() int {
	// count is initialized once when counter() is called and captured by the return function
	var count int = 0
	// Return an anonymous function(closure) that increments and return counts
	return func() int {
		count += 1
		return count
	}
}

func main() {
	// Create a counter instance with its own independent count state
	increment := counter()
	fmt.Println(increment()) // 1
	fmt.Println(increment()) // 2
}
