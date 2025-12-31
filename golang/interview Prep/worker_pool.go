/*
What is the Worker Pool Pattern?
The Worker Pool Pattern is a concurrency design pattern that 
efficiently manages multiple worker Goroutines to process tasks 
from a shared job queue.
*/

/*
✅ Why Use It?

Prevents excessive Goroutine creation (reduces memory and CPU overhead).

Limits the number of concurrent workers (useful for rate limiting).

Improves performance by reusing Goroutines instead of creating/destroying them frequently.
*/

/*
How the Worker Pool Works?
A job queue (channel) holds incoming tasks.

A fixed number of worker Goroutines fetch tasks from the queue.

Workers process jobs concurrently and return results (if needed).

Once all jobs are done, the pool shuts down.

*/

package main

import(
	"fmt"
	"sync"
	"time"
)

//worker function that processes job


func worker(id int, jobs <-chan int, result chan<-int,wg *sync.WaitGroup){
	defer wg.Done()
	for job:=range jobs{
		fmt.Printf("worker %d processing job %d\n",id,job)
		time.Sleep(time.Second)
		result<-job*2
	}
}

func worker_pool(){
	const numWorkers=3 //Number of Workers
	const numJobs=5  // Number of jobs

	jobs:=make(chan int , numJobs)
	results:=make(chan int, numJobs)

	var wg sync.WaitGroup

	//Create worker goroutines
	for i:=1;i<=numWorkers;i++{
		wg.Add(1)
		go worker(i,jobs,results,&wg)
	}

	//Send jobs to the job queue

	for j:=1;j<=numJobs;j++{
		jobs <-j
	}
	close(jobs)

	wg.Wait()
	close(results)

	for result:=range results{
          fmt.Println("Result: ",result)
	}

}

/*
Advantages of the Worker Pool Pattern
Advantage ✅	Why It's Useful? 🚀
Limits Goroutine Creation	Avoids spawning too many Goroutines, preventing high memory usage.
Efficient Resource Usage	Balances workload across a fixed number of workers.
Improves Throughput	Enables concurrent job processing, reducing execution time.
Avoids Goroutine Leaks	Workers stop gracefully after completing all tasks.
🔹 When to Use the Worker Pool Pattern?
✅ Processing large task queues efficiently (e.g., batch jobs, API requests)
✅ Limiting concurrent Goroutines to prevent excessive resource usage
✅ Handling concurrent I/O operations (e.g., web scraping, network requests)

Would you like a real-world example using a REST API or database queries? 🚀
*/