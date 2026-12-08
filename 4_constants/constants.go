package main

import "fmt"

const age = 30

func main() {
	const name = "Manish"
	fmt.Println(age)

	const (
		port = 5000
		host = "Localhost"
	)
	fmt.Println(port, host)
}
