package main

import "fmt"

func main() {
	q := `INSERT INTO jobs(project,status) VALUES ($1,$2) RETURNING id`
	fmt.Println(q, "demo", "queued")
}
