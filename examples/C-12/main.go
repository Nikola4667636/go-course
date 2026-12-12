package main

import "fmt"

type Rule func(int) bool

func all(rs ...Rule) Rule {
	return func(n int) bool {
		for _, r := range rs {
			if !r(n) {
				return false
			}
		}
		return true
	}
}
func main() {
	r := all(func(n int) bool { return n > 0 }, func(n int) bool { return n%2 == 0 })
	fmt.Println(r(2), r(3))
}
