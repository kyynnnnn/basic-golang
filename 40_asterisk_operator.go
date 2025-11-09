package main

import "fmt"

type Address struct {
	City, Province, Country string
}

func main() {
	address1 := Address{"Madiun", "Jawa Timur", "Indonesia"}
	address2 := &address1

	address2.City = "Surabaya"

	fmt.Println(address1)
	fmt.Println(address2)

	// address2 = &Address{"Jakarta", "DKI Jakarta", "Indonesia"}
	*address2 = Address{"Jakarta", "DKI Jakarta", "Indonesia"} // asterisk operator

	fmt.Println(address1)
	fmt.Println(address2)
}
