package main

import "fmt"

// any dapat menerima data apa saja
func Ups() any {
	// return 1
	// return true
	return "Ups"
}

func main() {
	kosong := Ups()
	fmt.Println(kosong)
}
