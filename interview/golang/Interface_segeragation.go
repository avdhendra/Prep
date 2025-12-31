/*
I - Interface Segregation Principle (ISP)
Definition: Clients should not be forced to depend on methods they do not use.
🔹 Bad Example (Violates ISP)

The Worker interface forces all workers to implement Work() and Eat(), but a robot does not eat.

type Worker interface {
    Work()
    Eat()
}

type Human struct{}

func (h Human) Work() {
    fmt.Println("Working...")
}

func (h Human) Eat() {
    fmt.Println("Eating...")
}

type Robot struct{}

func (r Robot) Work() {
    fmt.Println("Robot working...")
}

func (r Robot) Eat() { // ❌ ISP Violation: Robots don't eat
    panic("Robots do not eat!")
}
*/

package main

import "fmt"

type Workable interface {
    Work()
}

type Eatable interface {
    Eat()
}

type Human struct{}

func (h Human) Work() {
    fmt.Println("Human is working...")
}

func (h Human) Eat() {
    fmt.Println("Human is eating...")
}

type Robot struct{}

func (r Robot) Work() {
    fmt.Println("Robot is working...")
}

func interface_segeragation() {
    human := Human{}
    robot := Robot{}

    human.Work()
    human.Eat()

    robot.Work()
}