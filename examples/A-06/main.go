package main

import (
	"errors"
	"fmt"
	"io"
	"strings"
)

func main() {
	r := strings.NewReader("abc")
	b := make([]byte, 2)
	for {
		n, e := r.Read(b)
		fmt.Printf("%q %v\n", b[:n], e)
		if e != nil {
			break
		}
	}
	e := fmt.Errorf("read: %w", io.EOF)
	fmt.Println(errors.Is(e, io.EOF))
}
