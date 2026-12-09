package main

import "fmt"

// OrderStatus is an enum type stored as an integer
type OrderStatus int

// iota gives Received=0, Confirmed=1, Prepared=2, Delivered=3
const (
	Received OrderStatus = iota
	Confirmed
	Prepared
	Delivered
)

// OrderStatusString is an enum type stored as a string
type OrderStatusString string

// names must differ from the block above, and each line needs the type
const (
	ReceivedStr  OrderStatusString = "received"
	ConfirmedStr OrderStatusString = "confirmed"
	PreparedStr  OrderStatusString = "prepared"
	DeliveredStr OrderStatusString = "delivered"
)

// changeOrderStatus accepts only OrderStatus(int) values
func changeOrderStatus(status OrderStatus) {
	fmt.Println("change order status to", status)
}

// chageOrderStatusStr accepts only OrderStatusString values
func changeOrderStatusStr(status OrderStatusString) {
	fmt.Println("change order status to", status)
}
func main() {
	// pass Delivered(value 3) to the int-based function
	changeOrderStatus(Delivered)

	// pass ReceivedStr("received") to the string-based function
	changeOrderStatusStr(ReceivedStr)
}
