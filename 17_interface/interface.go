package main

import "fmt"

// paymenter defines the methods every payment gateway must have.
type paymenter interface {
	pay(amount float32)
	refund(amount float32, account string)
}

// payment holds any gateway that implements paymenter
type payment struct {
	gateway paymenter
}

// makePayment pay using the selected getway(open/close principle)
func (p payment) makePayment(amount float32) {
	p.gateway.pay(amount)
}

// makeRefund refunds using the selected gateway
func (p payment) makeRefund(amount float32, account string) {
	p.gateway.refund(amount, account)
}

type razorpay struct{}

func (r razorpay) pay(amount float32) {
	// logic to make payment
	fmt.Println("making payment using razorpay", amount)
}

// stripe is a payment gateway
type stripe struct{}

// pay makes a payment using stripe
func (s stripe) pay(amount float32) {
	fmt.Println("making payment using stripe", amount)
}

// fakepayment is a dummy gateway for testing
type fakepayment struct{}

// pay prints a test message instead of a real payment
func (f fakepayment) pay(amount float32) {
	fmt.Println("making payment using fake gateway for the testing purpose", amount)
}

// paypal is a payment gateway that supports payemnt and refund
type paypal struct{}

// pay makes a payment using paypal
func (p paypal) pay(amount float32) {
	fmt.Println("Making payment using paypal", amount)
}

// refund returns money to the given account using Paypal
func (p paypal) refund(amount float32, account string) {
	fmt.Println("Making refund using paypal amount is", amount, " & account Number is :", account)
}

func main() {
	// choose the gateway to use
	paypalGw := paypal{}

	// create payemnt and inject the gateway
	newPayment := payment{
		gateway: paypalGw,
	}

	// pay 100 using Paypal
	newPayment.makePayment(100)

	// refund 1000 to account BA001
	newPayment.makeRefund(1000, "BA001")
}
