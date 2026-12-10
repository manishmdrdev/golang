package main

import (
	"fmt"
)

// data send channel
// func processNum(numChan chan int) {
// 	for num := range numChan {
// 		fmt.Println("processing number", num)
// 	}
// }

func sum(result chan int, num1 int, num2 int) {
	sumResult := num1 + num2
	result <- sumResult

}

func main() {

	// data send channel
	// numChan := make(chan int)

	// // go processNum(numChan)

	// for {
	// 	numChan <- rand.IntN(100)
	// }

	// data received channel
	result := make(chan int)
	go sum(result, 4, 5)

	res := <-result
	fmt.Println(res)

	// messageChan := make(chan string)

	// messageChan <- "ping" // blocking

	// msg := <-messageChan

	// fmt.Println(msg)
}
