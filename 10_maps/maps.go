package main

import (
	"fmt"
	"maps"
)

// maps -> hash, object, dict
func main() {
	// creating map
	// m := make(map[string]string)

	// setting an element
	// m["name"] = "golang"
	// m["area"] = "backend"

	// get an element
	// fmt.Println(m["name"], m["area"])

	// IMP: if key does not exits in the map then it returns zero value
	// fmt.Println(m["phone"]) // It return the empty or zero

	// m := make(map[string]int)
	// m["age"] = 30
	// m["price"] = 50

	// fmt.Println(len(m))

	// delete the key form the map
	// delete(m, "age")
	// fmt.Println(m)

	// Create a map using a map literal instead of make
	// m := map[string]int{"price": 40, "phones": 3}

	// v, ok := m["phones"]
	// fmt.Println(v)
	// if ok {
	// 	fmt.Println("the key exists in the map")
	// } else {
	// 	fmt.Println("the key does not exist in the map")
	// }

	// Check if two maps contain the same key/value pairs
	m1 := map[string]int{"price": 40, "phones": 3}
	m2 := map[string]int{"price": 40, "phones": 3}

	fmt.Println(maps.Equal(m1, m2)) // true
}
