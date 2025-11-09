package main

import "fmt"

type Address struct {
	City, Province, Country string
}

func main() {
	address1 := Address{"Madiun", "Jawa Timur", "Indonesia"}
	address2 := &address1 // gunakan operator & untuk mendeklarasikan variable sebagaia pointer, penunjuk

	address2.City = "Surabaya" // seharusnya mengganti data pada address1, karena address2 adalah pointer dari address1

	fmt.Println(address1)
	fmt.Println(address2)
}
