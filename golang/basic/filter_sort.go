package main

import (
	"fmt"
	"sort"
)

type User struct {
	name string
	age  int64
}

func filterData(user []User) []User {
	var result []User

	for _, item := range user {
		if item.age < 50 {
			result = append(result, item)
		}
	}
	return result
}

func SortData(user []User) []User {
	sort.Slice(user, func(i int, j int) bool {
		return user[i].age > user[j].age
	})
	return user

}

func main6() {
	user := []User{
		{"Avdhendra", 50},
		{"Sarty", 60},
		{"Abhishek", 70},
		{"Kartike", 80},
		{"Shantunu", 40},
	}
	result1 := filterData(user)
	result2 := SortData(user)

	fmt.Println("Filtered Data")

	for _, item := range result1 {
		fmt.Println("result", item)
	}
	fmt.Println("Sorted Data")
	for _, item := range result2 {
		fmt.Println("result2", item)
	}

}
