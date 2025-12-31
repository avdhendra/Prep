// Definition: High-level modules should not depend on low-level modules. Both should depend on abstractions.
// 🔹 Bad Example (Violates DIP)

// Restaurant directly depends on Burger, making it hard to add new foods.
// go
// Copy
// Edit
// type Burger struct{}

// func (b Burger) Prepare() {
//     fmt.Println("Preparing burger")
// }

// type Restaurant struct {
//     burger Burger
// }

// func (r Restaurant) ServeFood() {
//     r.burger.Prepare()
// }

package main

import "fmt"

type Food interface {
    Prepare()
}

type Burger struct{}

func (b Burger) Prepare() {
    fmt.Println("Preparing burger")
}

type Pizza struct{}

func (p Pizza) Prepare() {
    fmt.Println("Preparing pizza")
}

type Restaurant struct {
    food Food
}

func (r Restaurant) ServeFood() {
    r.food.Prepare()
}

func dependency_injection() {
    burger := Burger{}
    pizza := Pizza{}

    r1 := Restaurant{food: burger}
    r2 := Restaurant{food: pizza}

    r1.ServeFood() // 🍔 Preparing burger
    r2.ServeFood() // 🍕 Preparing pizza
}