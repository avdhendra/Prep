package main

import (
	"fmt"
)

/* --------- Dependency (interface) --------- */

type Notifier interface {
	Send(message string) error
}

/* --------- Real implementation --------- */

type EmailNotifier struct{}

func (e EmailNotifier) Send(message string) error {
	fmt.Println("Email sent:", message)
	return nil
}

/* --------- Another implementation (for testing) --------- */

type SMSNotifier struct{}

func (s SMSNotifier) Send(message string) error {
	fmt.Println("SMS sent:", message)
	return nil
}

/* --------- Consumer (depends on interface) --------- */

type UserService struct {
	notifier Notifier
}

/* Constructor injection */

func NewUserService(n Notifier) *UserService {
	return &UserService{notifier: n}
}

func (u *UserService) RegisterUser(name string) {
	fmt.Println("User registered:", name)
	u.notifier.Send("Welcome " + name)
}

/* --------- Wiring (main) --------- */

func main() {

	// Choose dependency
	email := EmailNotifier{}
	// sms := SMSNotifier{}

	// Inject dependency
	userService := NewUserService(email)

	// Use service
	userService.RegisterUser("Alice")
}
