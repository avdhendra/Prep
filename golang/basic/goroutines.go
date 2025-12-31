package main

import (
	"fmt"
	"time"
)

//go routines no in parallelism


func fetchResource() string{
	time.Sleep(time.Second*2)
	return "some result"
}

func func_goroutines(){
  go fetchResource() //async

  //or
  go func(){
     fetchResource()
  }()
//   fmt.Print(result)

//channels are used to get the result from the go routines
}



func result(){
	resultch:=make(chan string) //-> unbuffer channel  is like a box with no size 
    resultch1:=make(chan string,10) //-> buffer channel with size 10 is like a box with 10 size for 
	resultch<- "foo" //writing in channel //-> is now FULL -> it will block ->block here

	//this code will never execute
	result:=<-resultch //reading from the channel

	fmt.Print(result)

	//there are two type of channel 
	/*
	buffered channel 
	unbuffered channel

	channel is golang will (buffered or unbuffered)always block if it is full
	*/

	go func(){
		result:=<-resultch
		fmt.Println(result)
	}()
	resultch<-"foo"

	// in here i transfer what ever the data i have before i recieve some data
	// unbuffered channel only as there no concept of box 

}