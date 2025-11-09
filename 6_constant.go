package main

import "fmt"

func main() {
	const firstName string = "Kurosaki"
	const lastName = "Ichigo"

	// error
	// firstName = "Naruto"
	// lastName = "Sasuke"

	fmt.Println(firstName)
	fmt.Println(lastName)

	// deklarasi multiple constant
	const (
		namaSatu = "Uchiha"
		namaDua  = "Itachi"
	)

	fmt.Println(namaSatu)
	fmt.Println(namaDua)
}
