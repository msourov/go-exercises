package main

import "fmt"

type PaymentProcessor interface {
	Pay(amount float64) string
}

type PayPal struct{}
type Stripe struct{}
type BankTransfer struct{}

func (pp PayPal) Pay(amount float64) string {
	return fmt.Sprintf("Paid %.2f through paypal", amount)
}

func (s Stripe) Pay(amount float64) string {
	return fmt.Sprintf("Paid %.2f through paypal", amount)
}

func (bt BankTransfer) Pay(amount float64) string {
	return fmt.Sprintf("Paid %.2f through Bank transfer", amount)
}

func Checkout(processor PaymentProcessor, amount float64) {
	fmt.Println(processor.Pay(amount))
}

