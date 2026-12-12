package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"
)

func main() {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(503) }))
	defer s.Close()
	c := &http.Client{Timeout: time.Second}
	r, e := c.Get(s.URL)
	if e != nil {
		panic(e)
	}
	defer r.Body.Close()
	fmt.Println(r.StatusCode)
}
