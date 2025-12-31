package main

import (
	"fmt"
	"reflect"
)

type User struct {
	Name string
	Age  int
}

func main_8() {
	u := User{Name: "Ana", Age: 28}
	v := reflect.ValueOf(&u).Elem() // addressable

	f := v.FieldByName("Age")
	if f.IsValid() && f.CanSet() && f.Kind() == reflect.Int {
		f.SetInt(30)
	}
	fmt.Println(u) // {Ana 30}

	t := reflect.TypeOf(u)
	for i := 0; i < t.NumField(); i++ {
		sf := t.Field(i)
		fmt.Println(sf.Name, sf.Type, sf.Tag)
	}
}
/*
reflect is a powerful package that allows a program to inspect, modify, 
and interact with values at runtime — even when their types are not known at compile time.

*/