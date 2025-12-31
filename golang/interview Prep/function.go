package main

import "fmt"

func multiply(a int, b int) int {
	return a * b
}

//multiple return value

func divide(a int,b int)(int, int){
	quotient:=a/b
	remainder:=a%b
	return quotient,remainder

}

// variadic function (multiple arguments)

func sum(numbers ...int){
	total:=0
	for _,num:=range numbers{
		total+=num
	}
	fmt.Println("Sum: ",total)

}


//pass function as an arguments

func operate(a int,b int , op func(int,int)int )int{
	return op(a,b)
}

func add(x int ,y int)int{
	return x+y
}



//closure function

func counter() func() int{
	count:=0
	return func() int{
		count++
		return count
	}
}


func function_signature() {
	result := multiply(4, 8)
	fmt.Println("product: ",result)
    
	q,r:=divide(10,3)
	fmt.Println("quotient: ",q,"remainder:",r)

	sum(1,2,3,4,5,8)

	result2:=operate(5,3,add)
	fmt.Println("Result:",result2)

	//anonymous function (without name)

	greet:=func(name string){
		fmt.Println("Hello",name)
	}

	greet("John")

	nextCount:=counter()
	fmt.Println(nextCount())
	fmt.Println(nextCount())
	fmt.Println(nextCount())
	
	/*
	Explanation:
counter() returns a function that increments count and returns its value.

count is declared inside counter(), but remains accessible to the returned function.

Even after counter() finishes executing, count persists in memory.

Each call to nextCount() increments count, proving that the closure retains its state
	*/

/*
Why Do Closures Work?
Closures work because Go retains the function’s environment (lexical scope) in memory. 
When a function captures variables from its surrounding scope, 
Go keeps them alive in memory as long as they are referenced.
*/

/*
"A closure in Go is a function that captures variables from its surrounding scope, 
even after the outer function has returned. It allows the function to retain state 
across multiple calls."
*/

/*
Are closures thread-safe in Go?
🟢 "No, closures are not inherently thread-safe. If a closure modifies shared state
 in a concurrent environment, you need to use synchronization mechanisms like 
 mutexes or channels."
*/
}