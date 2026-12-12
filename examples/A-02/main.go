package main

import "fmt"

func main() {
	a := make([]int, 2, 4)
	a[0] = 1
	b := a[:1]
	b = append(b, 9)
	fmt.Println(a, b)
	c := append(a[:2:2], 7)
	c[0] = 88
	fmt.Println(a, c)
	s := "Go ё🔒"
	fmt.Println(len(s))
	for i, r := range s {
		fmt.Printf("%d %U\n", i, r)
	}
}
