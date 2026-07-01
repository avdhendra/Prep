/*
What make does

make is a built-in function for creating and initializing only three types:

slices

maps

channels
*/
// package main

// import (
// 	"runtime"
// 	"sync"
// )

// func cpuWork() {
// 	x := 0
// 	for i := 0; i < 200_000_000; i++ {
// 		x += i
// 	}
// 	_ = x
// }

// func main() {
// 	runtime.GOMAXPROCS(2) // try changing to 1, 2, 4

// 	var wg sync.WaitGroup
// 	wg.Add(4)

// 	for i := 0; i < 4; i++ {
// 		go func() {
// 			defer wg.Done()
// 			cpuWork()
// 		}()
// 	}

// 	wg.Wait()
// }


package main

import (
	"runtime"
	"time"
)

func allocateJunk() {
	// Allocate ~8MB per call
	_ = make([]byte, 8<<20)
}

func main() {
	var m runtime.MemStats

	for i := 0; i < 200; i++ {
		allocateJunk()

		if i%20 == 0 {
			runtime.ReadMemStats(&m)
			println("HeapAlloc:", m.HeapAlloc/1024, "KB",
				"NumGC:", m.NumGC)
		}

		time.Sleep(10 * time.Millisecond)
	}
}
