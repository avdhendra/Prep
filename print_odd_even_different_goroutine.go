package main

import (
	"fmt"
	"sync"
)

func printOddValue(oddCh <-chan int,evenTurn chan<- bool,val1 *sync.WaitGroup){
     defer val1.Done()

	 for val:= range oddCh{
		fmt.Println("ODD_VALUE:",val)
		evenTurn<-true

	 }


}

func printEventValue(evenCh <-chan int,oddTurn chan<- bool ,val2 *sync.WaitGroup){
           defer val2.Done()

	 for val:= range evenCh{
		fmt.Println("EVEN_VALUE:",val)
		if val!=100{
            oddTurn<-true
		}
		

	 }
}

func executeLoop(oddTurn chan bool, evenTurn chan bool, oddCh chan int,evenCh chan int){
for i:=1;i<=100;i++{

		if i%2==1{
			<-oddTurn
			oddCh<-i
		}else{
			<-evenTurn
			evenCh<-i
		}
      
		


	}

	close(oddCh)
	close(evenCh)
}

func main(){
	oddCh:=make(chan int)
	evenCh:=make(chan int)

	evenTurn:=make(chan bool)
	oddTurn:= make(chan bool)

	var wg sync.WaitGroup
	  wg.Add(2)
	go printEventValue(evenCh,oddTurn,&wg)
	go printOddValue(oddCh,evenTurn,&wg)

	go executeLoop(oddTurn,evenTurn,oddCh,evenCh)
	oddTurn<-true
	
	
	wg.Wait()
}