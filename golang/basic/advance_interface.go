package main

import (
	"fmt"
	"strings"
)

type Storage interface {
	Get(id int) (any, error)
	Put(id int, val any) error
}

type UpgradedStorage interface {
	Storage
	deleteValue(id int) error
}

type FooStorage struct {
}

func (s *FooStorage) Get(id int) (any, error) {
	return nil, nil
}

func (s *FooStorage) Put(id int, val any) error {
	return nil
}
func (s *FooStorage) deleteValue(id int) error {
	return nil
}

type Server struct {
	store UpgradedStorage
}

//dependency inside the function FooStorage
// func updateValue(id int,val any )error{
// 	store:=&FooStorage{} //hardcoded dependency
// 	return store.Put(id,val)

// }

//use interface

func updateValue(id int, val any, store Storage) error {

	return store.Put(id, val)
}

func updateUpgradeValue(id int, val any, store UpgradedStorage) error {
	return store.deleteValue(1)
}

func advanced_interface() {
	s := &Server{
		store: &FooStorage{},
	}
	s.store.Get(1)

	updateValue(1, 20, s.store)

}

// dont use the prebuild function inside the function it is function dependency
type TransformFunc func(s string) string

func Uppercase(s string) string {
	return strings.ToUpper(s)
}

func transformString(s string , fn TransformFunc) string{
	return fn(s)
}

func advance_function(){
	fmt.Println(transformString("hello sailor!",Uppercase))
}