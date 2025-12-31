// Definition: A module should be open for extension, but closed for modification.
// 🔹 Bad Example (Violates OCP)

// Every time we add a new payment method, we modify the ProcessPayment function.
// go
// Copy
// Edit
// type PaymentProcessor struct{}

// func (p *PaymentProcessor) ProcessPayment(method string, amount float64) {
//     if method == "credit_card" {
//         fmt.Println("Processing credit card payment:", amount)
//     } else if method == "paypal" {
//         fmt.Println("Processing PayPal payment:", amount)
//     }
// }


package main

import "fmt"

type PaymentMethod interface {
    Pay(amount float64)
}

type CreditCard struct{}

func (c CreditCard) Pay(amount float64) {
    fmt.Println("Paid using Credit Card:", amount)
}

type PayPal struct{}

func (p PayPal) Pay(amount float64) {
    fmt.Println("Paid using PayPal:", amount)
}

func ProcessPayment(p PaymentMethod, amount float64) {
    p.Pay(amount)
}

func open_close() {
    cc := CreditCard{}
    pp := PayPal{}

    ProcessPayment(cc, 100)
    ProcessPayment(pp, 200)
}