package main

import (
	"fmt"
	"sort"
)

func main() {
	m := map[string]int{"a": 0, "b": 3}
	v, ok := m["z"]
	fmt.Println(v, ok)
	v, ok = m["a"]
	fmt.Println(v, ok)
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	fmt.Println(keys, struct{}{} == struct{}{})
}
