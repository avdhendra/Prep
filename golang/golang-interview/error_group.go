package main

import (
	"context"
	"fmt"

	"golang.org/x/sync/errgroup"
)

func main_3() {
	g, ctx := errgroup.WithContext(context.Background())
	fmt.Println(ctx)

	for i:=1;i<=3;i++{
		g.Go(func()error{
			if i==2{
				return fmt.Errorf("worker %d failed",i)
			}
			fmt.Println("Worker",i,"completed successfully")
			return nil
		})
	}
	if err:=g.Wait(); err!=nil{
		fmt.Println("Received error:",err)
	}
}