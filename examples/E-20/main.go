package main

import "fmt"

type Job struct{ Owner string }

func allowed(actor string, j Job) bool { return actor != "" && actor == j.Owner }
func main()                            { fmt.Println(allowed("alice", Job{"alice"}), allowed("bob", Job{"alice"})) }
