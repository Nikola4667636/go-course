package main

import (
	"fmt"
	"time"
)

func main() {
	type Entry struct {
		Value   string
		Expires time.Time
	}
	e := Entry{"queued", time.Now().Add(time.Second)}
	fmt.Println(time.Now().Before(e.Expires), e.Value)
}
