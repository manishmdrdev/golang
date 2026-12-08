package main

import "fmt"

func main() {
	// simple switch
	// score := 85
	// switch {
	// case score >= 90:
	// 	fmt.Println("A")
	// case score >= 80:
	// 	fmt.Println("B")
	// case score >= 70:
	// 	fmt.Println("C")
	// default:
	// 	fmt.Println("F")
	// }

	// multiple condition switch
	// switch time.Now().Weekday() {
	// case time.Saturday, time.Sunday:
	// 	fmt.Println("It's weekend")
	// default:
	// 	fmt.Println("It's workday")
	// }

	// type switch
	whoAmI := func(i interface{}) {
		switch t := i.(type) {
		case int:
			fmt.Println("Its an integer", t)
		case string:
			fmt.Println("Its an string", t)
		case bool:
			fmt.Println("Its an boolean", t)
		}
	}

	whoAmI(true)
}
