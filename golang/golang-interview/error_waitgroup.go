package main

import (
	"fmt"
	"sync"
)

func main_2() {
	var wg sync.WaitGroup
	errCh:=make(chan error,10)
	for i:=0;i<=5;i++{
		wg.Add(1)
		go func (id int){
			defer wg.Done()

			if id%2==0{
				errCh<- fmt.Errorf("worker %d failed",id)
				return
			}
			errCh<-nil
		}(i)
	}
	wg.Wait()
	close(errCh)

	for err:=range errCh{
		if err!=nil{
			fmt.Println("Received error:",err)
		}else{
			fmt.Println("Worker completed successfully")
		}
	}
}