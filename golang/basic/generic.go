package main

import "fmt"

type CustomMap[K comparable, V any] struct {
	data map[K]V
}

func (m *CustomMap[K, V]) Insert(k K, v V) error {
	m.data[k] = v
	return nil
}

/*
Use a pointer receiver (*CustomMap) if you need to modify the actual struct.
Use a value receiver (CustomMap) if the method doesn’t modify the struct or is used for reading values.
*/

func foo[T any](val T) {
	fmt.Println(val)
}

func NewCustomMap[K comparable, V any]() *CustomMap[K, V] {
	return &CustomMap[K, V]{
		data: make(map[K]V),
	}
}

func genericFunction() {
	m1 := NewCustomMap[string, int]()
	m1.Insert("foo", 1)

	foo[int](1)
	foo[string]("1")

}