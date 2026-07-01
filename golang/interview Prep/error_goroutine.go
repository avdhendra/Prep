






/*
Error Handling in Goroutines (Go)
When working with Goroutines in Go, handling errors properly is crucial because: ✅ Errors inside Goroutines don’t propagate to the main function.
✅ If a Goroutine panics, it won’t affect other Goroutines unless handled.
✅ Errors must be communicated back to the main routine.
*/

/*
Errors in Goroutines are lost


func worker(){
time.Sleep(1*time.Second)
err:=fmt.Errorf("worker failed")  // This error is lost!
fmt.Println(err)
}

func main(){
go worker()  // starts a goroutines but doesnt capture the error
time.Sleep(2*time.Second)
fmt.Println("Main  completed")


}




*/

//solution : use a channel to send errors

package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

func worker2(errCh chan error){
	time.Sleep(1*time.Second)
	err:=errors.New("Worker failed")
	errCh<-err
}

func captureGo_error(){
	errCh:=make(chan error,1) //// Buffered channel to avoid blocking
	go worker2(errCh)
	err:=<-errCh
	if err!=nil{
		fmt.Println("Error: ",err)

	}
	fmt.Println("Main completed")

}



/*
Difference Between sprintf and printf in Go
Function	Purpose	Output Destination	Returns Value?	Use Case
fmt.Sprintf	Formats a string	Returns the formatted string	✅ Yes (string)	When you need the formatted output as a string
fmt.Printf	Formats and prints	Directly prints to console (stdout)	❌ No	When you need to display output directly

*/


func worker_waitGroup(id int ,errCh chan error,wg *sync.WaitGroup){
	defer wg.Done()

	time.Sleep(time.Duration(id)*time.Second)
	if id%2==0{
		errCh<-errors.New(fmt.Sprintf("worker %d failed",id))
		return
	}
	fmt.Printf("Worker %d completed successfully",id)
}

func error_WaitGroup(){
	var wg sync.WaitGroup

	errCh:=make(chan error,5) //Buffered channel for errors

	for i:=1;i<=5;i++{
		wg.Add(1)
		go worker_waitGroup(i,errCh,&wg)
	}

	go func(){
		wg.Wait()
		close(errCh)
	}()

	for err:=range errCh{
		fmt.Println("error: ",err)
	}
	fmt.Println("Main completed")


}



//using context to cancel goroutines on error

//best practice: if one goroutine fail cancel all other using context



func worker_context(ctx context.Context,id int , wg *sync.WaitGroup,errCh chan error){

	defer wg.Done()

	select{
	case <-time.After(time.Duration(id)*time.Second):
		if id%2==0{
			errCh<-errors.New(fmt.Sprintf("worker %d failed",id))
			return
		}
		fmt.Printf("Worker %d completed Successfully",id)
	
	case <-ctx.Done():
		fmt.Printf("worker %d stopped due to cancellation \n",id)
		return
	}



}

func error_context(){
	ctx,cancel:=context.WithCancel(context.Background())
	var wg sync.WaitGroup
	errCh:=make(chan error,5)


	for i:=1;i<=5;i++{
		wg.Add(1)
		go worker_context(ctx,i,&wg,errCh)
	}

	go func (){
		err:=<-errCh
		fmt.Println("Error: ",err)
		cancel()
	}()

	wg.Wait()
	fmt.Println("main completed")
}



