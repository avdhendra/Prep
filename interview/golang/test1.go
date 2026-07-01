package main

import (
	"fmt"
	"sync"
)


func goPrintOdd(n int, oddCh,evenCh chan bool,wg *sync.WaitGroup){
	defer wg.Done()
	for i:=1;i<=n;i+=2{
		
		_,ok:=<-oddCh
		if !ok{
			return
		}
		fmt.Println("Odd Number",i)
		if i+1<=n{

			evenCh<-true
		}
	}
	close(evenCh)


}

func goPrintEven(n int , oddCh,evenCh chan bool,wg *sync.WaitGroup){
	defer wg.Done()
      for i:=2;i<=n;i+=2{
		
	     _,ok:=<-evenCh
		 if !ok{
			return
		 }
		 fmt.Println("Even Number",i)
		 if i+1<=n{
             oddCh<-true
		 }	
	  }
	  close(oddCh)
}

func printOddEven(n int){
	oddCh:=make(chan bool)
	evenCh:=make(chan bool)
	wg:=sync.WaitGroup{}

	wg.Add(2)
	go goPrintOdd(n,oddCh,evenCh,&wg)
	go goPrintEven(n,oddCh,evenCh,&wg)

	oddCh<-true
	wg.Wait()
}



func main3(){
	var input int
	fmt.Print("Enter Number")
	fmt.Scan(&input)

	printOddEven(input)

}


/*
What is a Goroutine in Golang?
A Goroutine is a lightweight concurrent function that runs independently in Golang.
It is managed by the Go runtime, not the operating system, making it much more efficient than traditional threads.

*/

/*
What is a Process?
A process is an instance of a program that is being executed.
Each process has:

Its own memory space (isolated from others)
Own CPU resources
Own execution context (stack, registers, etc.)
✅ Example of a Process:

When you open Google Chrome, a new process starts.
Opening another Chrome window creates a separate process.
*/

/*
What is a Thread?
A thread is a smaller unit of execution within a process.
Each thread:

Shares memory with other threads in the same process.
Has its own stack and execution context.
Can run independently and concurrently.
✅ Example of Threads in a Process:

Inside Google Chrome, each tab runs as a separate thread within the Chrome process.
*/