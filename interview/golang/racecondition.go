package main

import (
	"fmt"
	"sync"
)

func main() {
	x := 0
	var wg sync.WaitGroup

	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < 100000; i++ {
			x++ // write
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 100000; i++ {
			x++ // write
		}
	}()

	wg.Wait()
	fmt.Println(x)
}
