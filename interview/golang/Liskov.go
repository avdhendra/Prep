// Definition: A subclass should be replaceable with its parent class without breaking the system.
// 🔹 Bad Example (Violates LSP)

// ElectricCar removes functionality (Refuel()), violating LSP.
// go
// Copy
// Edit
// type Vehicle interface {
//     Refuel()
// }

// type PetrolCar struct{}

// func (p PetrolCar) Refuel() {
//     fmt.Println("Refueling petrol car...")
// }

// type ElectricCar struct{}

// func (e ElectricCar) Refuel() {
//     panic("Electric cars cannot be refueled!") // ❌ LSP Violation
// }

package main

import "fmt"

type FuelVehicle interface {
    Refuel()
}

type ElectricVehicle interface {
    Charge()
}

type PetrolCar struct{}

func (p PetrolCar) Refuel() {
    fmt.Println("Refueling petrol car...")
}

type Tesla struct{}

func (t Tesla) Charge() {
    fmt.Println("Charging Tesla...")
}

func liskov() {
    petrolCar := PetrolCar{}
    tesla := Tesla{}

    petrolCar.Refuel()
    tesla.Charge()
}