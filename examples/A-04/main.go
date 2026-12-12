package main

import "fmt"

type Counter struct{ N int }

func (c Counter) CopyInc() { c.N++ }
func (c *Counter) Inc()    { c.N++ }
func main() {
	c := Counter{}
	c.CopyInc()
	fmt.Println(c.N)
	c.Inc()
	p := &c
	p.Inc()
	fmt.Println(c.N)
}
