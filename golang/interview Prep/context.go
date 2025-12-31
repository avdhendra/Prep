/*
What is context in Go?
context is a standard package (context package in Go) that helps manage deadlines, timeouts, and cancellations across multiple Goroutines.

👉 It is essential in long-running operations like:
✅ API requests (cancel if a request takes too long).
✅ Database queries (timeout if a DB query hangs).
✅ Goroutine management (cancel background tasks).

*/

/*
Why is context needed?
Gracefully stop goroutines (Avoid memory leaks)
Prevent deadlocks (set time for operations)
pass metadata (like authentication token)
*/

/*
How context Works?
The context package provides 4 functions to create contexts:

Function	                              Purpose
context.Background()	               Root context, used when no parent is needed.
context.TODO()	                      Placeholder for incomplete implementation.
context.WithCancel(parent)	          Cancels Goroutines when needed.
context.WithTimeout(parent, duration)	Cancels Goroutines after a fixed time.
context.WithDeadline(parent, time.Time)	Cancels at a specific deadline.
context.WithValue(parent, key, value)	Stores key-value pairs in context.

*/



//using context.WithCancel() (cancel a goroutine manually)

package main

import (
	"context"
	"fmt"
	"time"
)

func worker1(ctx context.Context){
	for{
		select{
		case <-ctx.Done(): //detect cancellation
		   fmt.Println("Worker stopped")
		   return
		default:
			fmt.Println("working.. ")
			time.Sleep(1*time.Second)
		}
	}
}


//using context.WithValue() (pass data across context)

//scenario:pass request specific data

func processRequest(ctx context.Context){
	userId:=ctx.Value("userID")
	fmt.Println("Processing request for user: ",userId)
}


func worker_main(){
	ctx,cancel:=context.WithCancel(context.Background())
	go worker1(ctx)
	time.Sleep(3* time.Second)
	cancel()
	time.Sleep(1*time.Second)//give time for cleanup
}

func worker_timeOut(){
	ctx,cancel:=context.WithTimeout(context.Background(),2*time.Second)

	defer cancel()
	go worker1(ctx) // start
	time.Sleep(3*time.Second) //main function wait

}

func ctx_value(){
	ctx:=context.WithValue(context.Background(),"userID",3233)
	processRequest(ctx)
}


/*
 Best Practices for context
✅ Always use defer cancel() to avoid memory leaks.
✅ Pass context as the first argument in functions:

go
Copy
Edit
func fetchData(ctx context.Context) { ... }
✅ Don’t store context inside a struct (Pass it explicitly).
✅ Use context.WithTimeout for time-limited operations.
✅ Use context.WithValue only for request-scoped metadata (Not for general data storage).

*/