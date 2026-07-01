package main

import "fmt"

// Vehicle interface with a method that each vehicle type must implement
type Vehicle interface {
	FuelEfficiency() float64
}

// Car struct
type Car struct {
	fuel     float64
	distance float64
}

// Truck struct
type Truck struct {
	fuel     float64
	distance float64
}

// Motorcycle struct
type Motorcycle struct {
	fuel     float64
	distance float64
}

// Methods to satisfy Vehicle interface
func (c Car) FuelEfficiency() float64 {
	return c.distance / c.fuel
}

func (t Truck) FuelEfficiency() float64 {
	return t.distance / t.fuel
}

func (m Motorcycle) FuelEfficiency() float64 {
	return m.distance / m.fuel
}

// Function to print fuel efficiency of any Vehicle
func printFuelEfficiency(v Vehicle) {
	fmt.Printf("%T fuel efficiency: %.2f km/l\n", v, v.FuelEfficiency())
}

func interview() {
	// Create instances of Car, Truck, and Motorcycle
	car := Car{fuel: 100, distance: 800}
	truck := Truck{fuel: 100, distance: 800}
	motorcycle := Motorcycle{fuel: 100, distance: 800}

	// Print the fuel efficiency of each vehicle
	printFuelEfficiency(car)
	printFuelEfficiency(truck)
	printFuelEfficiency(motorcycle)
}


/*
package main

import "fmt"

type Car struct {
	fuel     float64
	distance float64
}

type Truck struct {
	fuel     float64
	distance float64
}

type Motorcycle struct {
	fuel     float64
	distance float64
}

func printFuelEfficiency(v any) {
	switch vehicle := v.(type) {

	case Car:
		eff := vehicle.distance / vehicle.fuel
		fmt.Printf("Car efficiency: %.2f km/l\n", eff)

	case Truck:
		eff := vehicle.distance / vehicle.fuel
		fmt.Printf("Truck efficiency: %.2f km/l\n", eff)

	case Motorcycle:
		eff := vehicle.distance / vehicle.fuel
		fmt.Printf("Motorcycle efficiency: %.2f km/l\n", eff)

	default:
		fmt.Println("Unknown type")
	}
}

func main() {
	car := Car{fuel: 100, distance: 800}
	truck := Truck{fuel: 100, distance: 600}
	motorcycle := Motorcycle{fuel: 20, distance: 800}

	printFuelEfficiency(car)
	printFuelEfficiency(truck)
	printFuelEfficiency(motorcycle)
}

*/
