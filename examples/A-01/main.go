package main

import "fmt"

func main() {
	var n uint8 = 255
	fmt.Println(n + 1)
	type Severity int
	var s Severity = 2
	fmt.Printf("%T %v\n", s, s)
	for i := 0; i < 5; i++ {
		if i%2 == 0 {
			continue
		}
		fmt.Println(i)
	}
}
