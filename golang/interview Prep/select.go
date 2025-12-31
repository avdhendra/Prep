package main
import (
	"fmt"
	"time"
)

func Select_func(){

	ch1:=make(chan string)
	ch2:=make(chan string)

	go func(){
		time.Sleep(2*time.Second)
		ch1<-"Data from channel 1"
	}()

	go func(){
		time.Sleep(1*time.Second)
		ch2<-"Data from channel 2"
	}()

	select{
	case msg1:=<-ch1:
		fmt.Println(msg1)
	case msg2:=<-ch2:
		fmt.Println(msg2)
	case <-time.After(3*time.Second):
		fmt.Println("TimeOut reached")

	}


	ch := make(chan string)

	go func() {
		time.Sleep(3 * time.Second) // Simulating delay
		ch <- "Data received"
	}()

	select {
	case msg := <-ch:
		fmt.Println(msg)
	case <-time.After(2 * time.Second): // Timeout after 2 seconds
		fmt.Println("Timeout! No response received.")
	}


	ch4 := make(chan string)

	select {
	case msg := <-ch4:
		fmt.Println("Received:", msg)
	default:
		fmt.Println("No message received, moving on...")
	}
// The default case ensures the program doesn’t block.
}

/*

 5 Key Use Cases for select
Use Case	Example Scenario
1️⃣ Handling Multiple Channels	Reading from multiple Goroutines at once.
2️⃣ Timeouts & Deadlock Prevention	Avoids waiting indefinitely for a response.
3️⃣ Non-Blocking Channel Operations	Checks if a channel is ready without blocking.
4️⃣ Goroutine Cancellation	Cancels Goroutines when the main function exits.
5️⃣ Fan-In Pattern (Multiplexing)	Combines multiple channels into one.
*/



/*
 When Should You Use select?
✔ Handling multiple channels at once (e.g., multiple Goroutines).
✔ Preventing deadlocks with timeouts (time.After).
✔ Avoiding blocking operations with default case.
✔ Cancelling Goroutines using context.Context.
✔ Combining multiple channels (fan-in pattern
*/