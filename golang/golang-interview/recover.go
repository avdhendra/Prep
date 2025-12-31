package main

import "fmt"

func main_6() {
	fmt.Println("Start")
	defer func(){
		if r:=recover(); r!=nil{
			fmt.Println("Recovered from panic:",r)
		}
	}()
	panic("A severe error occurred")
	fmt.Println("End")
}
/*
panic: throw → program starts unwinding.

recover: catch → stops unwinding if used inside a deferred function.
*/

