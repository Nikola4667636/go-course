package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	ch := make(chan int, 1)
	ch <- 7
	select {
	case v := <-ch:
		fmt.Println(v)
	case <-ctx.Done():
		fmt.Println(ctx.Err())
	}
	<-ctx.Done()
	fmt.Println(ctx.Err())
}
