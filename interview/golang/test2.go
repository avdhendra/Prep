package main

import (
	"fmt"
	"sync"
)

func isPrime(x int) bool {
	if x < 2 {
		return false
	}
	if x == 2 {
		return true
	}
	if x%2 == 0 {
		return false
	}
	for i := 3; i*i <= x; i += 2 {
		if x%i == 0 {
			return false
		}
	}
	return true
}

func primeWorker(primeCh <-chan int, out chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()
	for n := range primeCh {
		out <- fmt.Sprintf("Prime: %d", n)
	}
}

func evenWorker(evenCh <-chan int, out chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()
	for n := range evenCh {
		out <- fmt.Sprintf("Even : %d", n)
	}
}

func oddWorker(oddCh <-chan int, out chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()
	for n := range oddCh {
		out <- fmt.Sprintf("Odd  : %d", n)
	}
}

func printOddEvenPrime(n int) {
	primeCh := make(chan int)
	evenCh := make(chan int)
	oddCh := make(chan int)

	out := make(chan string) // single response channel (keeps order with dispatcher waiting)

	var wg sync.WaitGroup
	wg.Add(3)

	go primeWorker(primeCh, out, &wg)
	go evenWorker(evenCh, out, &wg)
	go oddWorker(oddCh, out, &wg)

	// Dispatcher: sends 1..n to the correct goroutine, waits for its output each time
	for i := 1; i <= n; i++ {
		if isPrime(i) {
			primeCh <- i
		} else if i%2 == 0 {
			evenCh <- i
		} else {
			oddCh <- i
		}

		// wait for the corresponding worker to respond, so output stays in order
		fmt.Println(<-out)
	}

	close(primeCh)
	close(evenCh)
	close(oddCh)

	wg.Wait()
	close(out)
}

func main() {
	var n int
	fmt.Print("Enter N: ")
	fmt.Scan(&n)

	printOddEvenPrime(n)
}
