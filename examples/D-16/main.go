package main

import "fmt"

func main() {
	seen := map[string]bool{}
	n := 0
	for _, id := range []string{"e1", "e1", "e2"} {
		if seen[id] {
			continue
		}
		seen[id] = true
		n++
	}
	fmt.Println(n)
}
