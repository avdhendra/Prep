package main

import "fmt"

type User1 struct {
	Name string
	Age  int
}

func (u *User1) Birthday() {
	u.Age++
}

func main_10() {
	u := User1{"Alice", 29}
	u.Birthday()       // Go automatically takes &u
	fmt.Println(u.Age) // 30

	p := &u
	p.Birthday()
	fmt.Println(u.Age) // 31
}
