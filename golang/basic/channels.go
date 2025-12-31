package main

import (
	"fmt"
	
)




func result_channel(){
	
   resultChannel:=make(chan string,128)
   resultChannel<-"A"
   resultChannel<-"B"
   resultChannel<-"C"
   close(resultChannel) //msg channel is closed

   msg:=<-resultChannel
   fmt.Print(msg)

   for msg:= range resultChannel{
	fmt.Println("the message -> ",msg) // this going to block because there is no stop

   }

}

/*
You CANNOT send data to a closed channel (it causes a panic).
✔ You CAN still read from a closed channel (until it's empty).
✔ range on a channel automatically stops when the channel is closed.
✔ Use recover() or a select statement to avoid panics when sending.
*/

/*
Advantages of Goroutines over threads
Goroutines are extremely cheap when compared to threads. They are only a few kb in 
stack size and the stack can grow and shrink according to the needs of the 
application whereas in the case of threads the stack size has to be specified and is fixed.
The Goroutines are multiplexed to a fewer number of OS threads. There might be only 
one thread in a program with thousands of Goroutines. If any Goroutine in that 
thread blocks say waiting for user input, then another OS thread is created and the 
remaining Goroutines are moved to the new OS thread. All these are taken care of by 
the runtime and we as programmers are abstracted from these intricate details and are given a clean API to work with concurrency.
Goroutines communicate using channels. Channels by design prevent race conditions from happening when accessing shared memory using Goroutines. Channels can be thought of as a pipe using which Goroutines communicate. We will discuss channels in detail in the next tutorial.
*/

/*
When a new Goroutine is started, the goroutine call returns immediately. Unlike functions, the control does not wait for the Goroutine to finish executing. The control returns immediately to the next line of code after the Goroutine call and any return values from the Goroutine are ignored.
The main Goroutine should be running for any other Goroutines to run. If the main Goroutine terminates then the program will be terminated and no other Goroutine will run.
*/

/*
Unbuffered Channel Size
An unbuffered channel (make(chan T)) is just a small internal structure in Go’s runtime.

The size of an unbuffered channel does not depend on the type T.
Typically, it is around 16-24 bytes (on 64-bit systems) due to internal pointers and metadata.
*/

/*
Buffered Channel Size
A buffered channel (make(chan T, N)) has additional space for storing N values in memory.

The total size depends on:
The internal channel structure (Go runtime overhead).
The size of T (each buffered element's size).
The capacity N (how many elements are stored).
*/

/*
Sends and receives to a channel are blocking by default. What does this mean? When data is sent to a channel, the control is blocked in the send statement until some other Goroutine reads from that channel. Similarly, when data is read from a channel, the read is blocked until some Goroutine writes data to that channel.

This property of channels is what helps Goroutines communicate effectively without the use of explicit locks or conditional variables that are quite common in other programming languages.
*/

/*
write the data in channel inside goroutines
*/


/*
One important factor to consider while using channels is deadlock. 
If a Goroutine is sending data on a channel, then it is expected that some other 
Goroutine should be receiving the data.
 If this does not happen, then the program will panic at runtime with Deadlock.
*/

/*
Similarly, if a Goroutine is waiting to receive data from a channel, then some other 
Goroutine is expected to write data on that channel, else the program will panic.
*/


func sendData(sendch chan<- int) {
	sendch <- 10
}

func main_1() {
	sendch := make(chan<- int)
	go sendData(sendch)
	//fmt.Println(<-sendch)
}

/*
we create send only channel sendch in line no. 10. chan<- int denotes a send 
only channel as the arrow is pointing to chan. We try to receive data from a send 
only channel in line no. 12. This is 
not allowed and when the program is run, the compiler will complain stating,
*/


/*
All is well but what is the point of writing to a send only channel if it cannot be read from!

This is where channel conversion comes into use. It is possible to convert a bidirectional channel to 
a send only or receive only channel but not the vice versa.
*/


func sendData1(sendch chan<- int) {
	sendch <- 10
}

func main_2() {
	chnl := make(chan int)
	go sendData1(chnl)
	fmt.Println(<-chnl)
}

func producer(chnl chan int) {
	for i := 0; i < 10; i++ {
		chnl <- i
	}
	close(chnl)
}
func main_3() {
	ch := make(chan int)
	go producer(ch)
	for {
		v, ok := <-ch
		if ok == false {
			break
		}
		fmt.Println("Received ", v, ok)
	}
}