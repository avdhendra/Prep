/*
Mutex vs. Channels for Concurrency Control
Feature	sync.Mutex	Channels (chan)
Concept	Locks access to shared data	Message-passing (no shared state)
Risk of Deadlocks?	Possible	Avoided
Performance	Fast for simple cases	Scales better for high concurrency
Complexity	Requires careful unlocking	More structured & safer

*/

package main

import (
	"fmt"
	"sync"
	"time"
)

var counter1 int
var mutex sync.Mutex // Mutex for safe concurrent access

func worker_mut(wg *sync.WaitGroup) {
	defer wg.Done()

	for i := 0; i < 5; i++ {
		mutex.Lock() // Lock before modifying shared resource
		counter1++
		mutex.Unlock() // Unlock after modification

		time.Sleep(100 * time.Millisecond)
	}
}

func mutex_main() {
	var wg sync.WaitGroup

	for i := 0; i < 3; i++ {
		wg.Add(1)
		go worker_mut(&wg)
	}

	wg.Wait() // Wait for all Goroutines to finish
	fmt.Println("Counter:", counter) // Always correct value
}




//prevent race condition with channel

func race_worker(id int,counter chan int,done chan bool){

	for i:=0;i<5;i++{
		counter<-1 //send increment request through the channel

		time.Sleep(100*time.Millisecond)
	}
	done <-true //notify that this worker is done


}



func race_worker_main(){
	counter:=make(chan int) //channel for increment counter

	done:=make(chan bool)

	go func(){
		count:=0
		for{
			select{
			case inc:=<-counter:
				count+=inc
			case <-done:
				fmt.Println("final counter: ",count)
				return 
			}
		}
	}()

	for i:=0;i<3;i++{
		go race_worker(i,counter,done)
	}
	time.Sleep(2*time.Second)
}