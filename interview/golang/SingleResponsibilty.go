
//Definition: A class/module should have only one reason to change (one responsibility).
// package main

// import "fmt"

// type Order struct {
//     orderID int
// }

// // ❌ Violates SRP: Order struct also processes payment
// func (o *Order) ProcessPayment(amount float64) {
//     fmt.Println("Processing payment:", amount)
// }


package main

import "fmt"

type Order struct {
    orderID int
}

func (o *Order) PlaceOrder() {
    fmt.Println("Order placed successfully")
}

type PaymentProcessor struct{}

func (p *PaymentProcessor) ProcessPayment(amount float64) {
    fmt.Println("Processing payment:", amount)
}

func SingleResponsibility() {
    order := Order{}
    payment := PaymentProcessor{}

    order.PlaceOrder()
    payment.ProcessPayment(100.50)
}