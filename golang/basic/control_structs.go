package main

import "fmt"

func control_struct() {
	numbers:=[]int {1,2,3,4,5,8,}
	for i := 0; i < 10; i++ {
		fmt.Println("it",i)
	}

	for i:=0;i<len(numbers);i++{
		fmt.Println("it:",numbers[i])
	}

	for i:=range numbers{
		fmt.Println(i)
	}
}