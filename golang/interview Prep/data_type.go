package main

import "fmt"

// int and uint
/*
int8	8-bit	-128 to 127
int16	16-bit	-32,768 to 32,767
int32	32-bit	-2,147,483,648 to 2,147,483,647
int64	64-bit	-9,223,372,036,854,775,808 to 9,223,372,036,854,775,807
uint8	8-bit	0 to 255
uint16	16-bit	0 to 65,535
uint32	32-bit	0 to 4,294,967,295
uint64	64-bit	0 to 18,446,744,073,709,551,615

*/
/*
Floating-Point Numbers
Type	Size	Precision
float32	32-bit	6-7 decimal digits
float64	64-bit	15-16 decimal digits

*/


/*
Complex Numbers
Type	Size
complex64	64-bit (32-bit real + 32-bit imaginary)
complex128	128-bit (64-bit real + 64-bit imaginary)
*/
func data_type(){
	var a int =100
	var b uint=200

	var isActive bool = true
    fmt.Println(isActive) // Output: true

	fmt.Println(a,b)
	var pi float64 = 3.14159
    fmt.Println(pi)


	var c complex64 = complex(3, 4)
    fmt.Println(c) // Output: (3+4i)

	var message string = "Hello, Go!"
    fmt.Println(message)
}