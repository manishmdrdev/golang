package main

import (
	"fmt"
	"time" // for working with dates and times
)

type order struct {
	id        string    // unique identifier of the order
	amount    float32   // total price of the order
	status    string    // current state ("received", "confirmed")
	createdAt time.Time // when the order was created(nanosecond precision)
}

func newOrder(id string, amount float32, status string) *order {
	// initial setup goes here....
	myOrder := order{
		id:     id,
		amount: amount,
		status: status,
	}

	return &myOrder
}

func (o *order) changeStatus(status string) {
	o.status = status
}

func (o order) getAmount() float32 {
	return o.amount
}

func main() {
	// // Create a new order using a struct literal with named fields.
	// // if you don't set any field, default value is zero value
	// myOrder := order{
	// 	id:        "1",
	// 	amount:    50.00,
	// 	status:    "received",
	// 	createdAt: time.Now(), //set to the current time
	// }

	// myOrder.changeStatus("confirmed")
	// fmt.Println(myOrder)

	// fmt.Println(myOrder.getAmount())

	myOrder := newOrder("1", 30.50, "received")
	fmt.Println(myOrder.amount)

	// inline struct
	language := struct {
		name   string
		isGood bool
	}{"golang", true}

	fmt.Println(language)
}
