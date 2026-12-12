package main

import "fmt"

func main() {
	fmt.Println(`UPDATE jobs SET status='running' WHERE id=$1 AND status='queued' RETURNING id`)
}
