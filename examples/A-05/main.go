package main

import "fmt"

type Runner interface{ Run() }
type R struct{}

func (*R) Run() {}
func unique[T comparable](a []T) []T {
	m := map[T]bool{}
	var b []T
	for _, v := range a {
		if !m[v] {
			b = append(b, v)
			m[v] = true
		}
	}
	return b
}
func main() { var r *R; var x Runner = r; fmt.Println(x == nil); fmt.Println(unique([]int{1, 2, 1})) }
