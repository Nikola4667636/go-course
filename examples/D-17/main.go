package main

import "fmt"

func main() {
	type E struct {
		ID   string
		Sent bool
	}
	out := []E{{"e1", false}}
	for _, e := range out {
		if !e.Sent {
			fmt.Println("publish", e.ID)
		}
	}
}
