package main

import (
	"errors"
	"fmt"
)
func worker(id int,errCh chan <-error){
	if id==2{
		errCh<-errors.New("error from worker 2")
		return
	}
	errCh<-nil
}

func main2(){
	errch:=make(chan error,3)

	for i:=1;i<=3;i++{
		go worker(i,errch)
	}
	for i:=1;i<=3;i++{
		if err:=<-errch; err!=nil{
           fmt.Println("Received error:",err)
		}else{
			fmt.Println("Worker completed successfully")
		}
	}
}

