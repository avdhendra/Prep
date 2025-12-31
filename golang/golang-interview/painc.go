package main

import "fmt"

func main_4() {
	fmt.Println("Hello, World!")
	panic("Something Went Wrong")
	fmt.Print("End of main")	
	p:=new (int)
	*p=40
}

/*
. new — Allocates memory for any type

Purpose: Allocates zeroed storage for a value type (like int, struct, array) and returns a pointer to it.

Return type: A pointer to the allocated type.

Use case: For basic types or structs when you just need an empty (zero-valued) pointer.

Example:

p := new(int)
fmt.Println(*p) // Output: 0
*p = 42
fmt.Println(*p) // Output: 42


Here, new(int) allocates memory for an integer initialized to 0 and returns *int.

⚙️ 2. make — Initializes slices, maps, and channels

Purpose: Allocates and initializes Go built-in reference types: slice, map, and chan.

Return type: A value of the given type, not a pointer.

Use case: When you need a usable, initialized slice/map/channel — not just memory for one.
*/