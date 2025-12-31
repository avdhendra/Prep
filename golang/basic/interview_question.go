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
